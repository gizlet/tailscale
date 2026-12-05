use crate::helper::{self, Done};
use crate::page::{Action, Page, Qr, Row};
use rayui::prelude::*;
use std::collections::{BTreeMap, BTreeSet, VecDeque};
use std::path::PathBuf;
use std::sync::mpsc::{Receiver, TryRecvError};

#[derive(Clone)]
pub enum Msg {
    Activate(String),
    Close,
    Confirm,
    Edit(KeyboardMsg),
    Mask,
}

enum Overlay {
    Confirm {
        id: String,
        label: String,
        question: String,
        danger: bool,
    },
    Edit {
        id: String,
        keyboard: Keyboard,
        secret: bool,
    },
}

pub struct Settings {
    helper: PathBuf,
    page: Option<Result<Page, String>>,
    work: Option<Receiver<Done>>,
    asked: f64,
    pending: BTreeMap<String, String>,
    working: BTreeSet<String>,
    queued: VecDeque<Action>,
    overlay: Option<Overlay>,
    error: Option<(String, f64)>,
}

fn tr(en: &'static str, zh: &'static str) -> &'static str {
    if Strings::current() == Strings::ZH {
        zh
    } else {
        en
    }
}

/// Every Chinese string shown by this program or returned by `tailscale-service settings`
/// (`cmd/tailscale-service/settings.go`), pre-seeded before the first frame so no
/// font-atlas rebuild spike occurs on handhelds.
const SEED_ZH: &[&str] = &[
    // settings/src/app.rs
    "无法读取设置",
    "正在读取设置",
    "Fn  退出",
    "显示",
    "隐藏",
    "失败：",
    // cmd/tailscale-service/settings.go
    "账户",
    "设置",
    "Tailscale 未运行",
    "启动后即可登录和更改设置。",
    "启动 Tailscale",
    "无法启动 Tailscale：",
    "正在启动 Tailscale",
    "未登录",
    "登录后，这台掌机会加入你的 tailnet。按“登录”，再用手机扫描二维码。",
    "登录",
    "重新获取登录二维码",
    "用手机扫码并登录 Tailscale",
    "使用 Auth Key 登录",
    "等待批准",
    "需要 tailnet 管理员在 Tailscale 管理后台批准这台设备。",
    "登录账户",
    "连接",
    "已连接",
    "正在连接",
    "已断开",
    "Tailscale 地址",
    "MagicDNS 名称",
    "退出登录",
    "退出 Tailscale 登录？在重新登录前，这台掌机会离开你的 tailnet。",
    "连接到 tailnet",
    "阻止传入连接",
    "设备名称",
    "Tailscale 版本",
    "Tailscale 没有获取到登录二维码，请检查网络后重试。",
    "Auth Key 未被接受，请检查后重试。",
    "设备名称只能包含最多 63 个字母、数字和连字符。",
    "Tailscale 未运行，请先启动它。",
    "Tailscale 没有及时响应，请重试。",
];

fn seed_text_for(strings: Strings) -> Vec<String> {
    if strings == Strings::ZH {
        SEED_ZH.iter().map(|&s| s.to_owned()).collect()
    } else {
        Vec::new()
    }
}

impl Settings {
    pub fn new(helper: PathBuf) -> Self {
        Self {
            helper,
            page: None,
            work: None,
            asked: f64::NEG_INFINITY,
            pending: BTreeMap::new(),
            working: BTreeSet::new(),
            queued: VecDeque::new(),
            overlay: None,
            error: None,
        }
    }

    fn send(&mut self, action: Option<Action>, now: f64) {
        self.asked = now;
        self.work = Some(helper::start(self.helper.clone(), action));
    }

    fn act(&mut self, action: Action, toggle: bool, now: f64) {
        if let Action::Set(id, value) = &action {
            if toggle {
                self.pending.insert(id.clone(), value.clone());
            }
            self.queued
                .retain(|other| !matches!(other, Action::Set(key, _) if key == id));
        }
        if !toggle {
            self.working.insert(action.id().to_owned());
        }
        if self.work.is_some() {
            self.queued.push_back(action);
        } else {
            self.send(Some(action), now);
        }
    }

    fn activate(&mut self, id: String, now: f64) {
        if self.working.contains(&id) {
            return;
        }
        let Some(Ok(page)) = &self.page else { return };
        match page.rows.iter().find(|row| row.id() == Some(&id)) {
            Some(Row::Toggle { value, .. }) => {
                let on = self.pending.get(&id).map_or(*value, |v| v == "true");
                self.act(Action::Set(id, (!on).to_string()), true, now);
            }
            Some(Row::Button {
                label,
                danger,
                confirm: Some(question),
                ..
            }) => {
                self.overlay = Some(Overlay::Confirm {
                    id,
                    question: question.clone(),
                    label: label.clone(),
                    danger: *danger,
                });
            }
            Some(Row::Button { .. }) => self.act(Action::Press(id), false, now),
            Some(Row::Text {
                label,
                value,
                secret,
                max,
                ..
            }) => {
                let keyboard = Keyboard::new(label, value).masked(*secret).max_len(*max);
                self.overlay = Some(Overlay::Edit {
                    id,
                    keyboard,
                    secret: *secret,
                });
            }
            _ => {}
        }
    }

    fn item(&self, item: &Row) -> Element<Msg> {
        let label = item.label();
        let entry = match item {
            Row::Section { .. } => section(label),
            Row::Busy { .. } => list_row(label).trailing(Trailing::Spinner),
            Row::Notice { body, .. } => {
                let mut lines = vec![text(label).style(Type::BodyStrong).fill_width().wrap()];
                if !body.is_empty() {
                    lines.push(text(body).role(Role::OnSurfaceVariant).wrap().fill_width());
                }
                surface(lines).pad(16.0).gap(6.0).fill_width()
            }
            Row::Info { value, .. } => list_row(label).detail(value),
            Row::Link { url, qr, .. } => {
                let qr = qr.clone();
                let image =
                    custom(move |p, bounds, _| draw_qr(p, bounds, &qr)).size(Size::Fixed(248.0), Size::Fixed(248.0));
                row([
                    image,
                    column([
                        text(label).style(Type::BodyStrong).wrap().fill_width(),
                        text(url)
                            .style(Type::Label)
                            .role(Role::OnSurfaceVariant)
                            .wrap()
                            .fill_width(),
                    ])
                    .gap(12.0)
                    .fill_width(),
                ])
                .gap(24.0)
                .align(Align::Center)
                .pad(12.0)
                .fill_width()
            }
            Row::Toggle { id, value, .. } => {
                let on = self.pending.get(id).map_or(*value, |v| v == "true");
                list_row(label).trailing(Trailing::Switch(on))
            }
            Row::Button { danger, .. } => list_row(label)
                .role(if *danger { Role::Error } else { Role::Primary })
                .trailing(Trailing::Chevron),
            Row::Text { value, secret, .. } => {
                let entry = list_row(label).trailing(Trailing::Chevron);
                if value.is_empty() {
                    entry
                } else {
                    entry.detail(if *secret { "••••••••" } else { value })
                }
            }
        };
        if let Some(id) = item.id() {
            let entry = if self.working.contains(id) {
                entry.trailing(Trailing::Spinner)
            } else {
                entry
            };
            entry.on_press(Msg::Activate(id.into())).key(("control", id))
        } else if item.focusable() {
            entry.focusable().key(("value", label))
        } else {
            entry.key(("heading", label))
        }
    }
}

impl App for Settings {
    type Msg = Msg;

    fn title(&self) -> String {
        "Tailscale".into()
    }
    fn sounds(&self) -> bool {
        false
    }
    fn seed_text(&self) -> Vec<String> {
        seed_text_for(Strings::current())
    }

    fn view(&self) -> Element<Msg> {
        let items = match &self.page {
            Some(Ok(data)) => data.rows.iter().map(|item| self.item(item)).collect(),
            Some(Err(error)) => vec![self.item(&Row::Notice {
                label: tr("Can't read the settings", "无法读取设置").into(),
                body: error.clone(),
            })],
            None => vec![list_row(tr("Reading the settings", "正在读取设置")).trailing(Trailing::Spinner)],
        };
        let body = column([
            column(items).gap(5.0).pad(6.0).fill().scroll(),
            text(tr("Fn  Exit", "Fn  退出"))
                .style(Type::Caption)
                .role(Role::OnSurfaceVariant),
        ])
        .gap(6.0)
        .fill();
        let overlay = match &self.overlay {
            Some(Overlay::Confirm {
                label,
                question,
                danger,
                ..
            }) => {
                let prompt = dialog(label, question)
                    .action(Strings::current().cancel, Msg::Close)
                    .on_back(Msg::Close);
                let prompt = if *danger {
                    prompt.danger(label, Msg::Confirm)
                } else {
                    prompt.action(label, Msg::Confirm)
                };
                Some(prompt.into())
            }
            Some(Overlay::Edit { keyboard, secret, .. }) => {
                let mut keyboard = keyboard.clone();
                if *secret {
                    let hint = if keyboard.masked {
                        tr("Show", "显示")
                    } else {
                        tr("Hide", "隐藏")
                    };
                    keyboard.title = format!("{}   ·   X {hint}", keyboard.title);
                    Some(secret_keyboard(&keyboard, hint))
                } else {
                    Some(keyboard.view(Msg::Edit))
                }
            }
            None => None,
        };
        page("Tailscale")
            .body(body)
            .overlay(self.error.as_ref().map(|(msg, since)| toast(msg, since.to_bits())))
            .overlay(overlay)
            .into()
    }

    fn update(&mut self, msg: Msg, cx: &mut Cx) {
        match msg {
            Msg::Activate(id) => self.activate(id, cx.now),
            Msg::Close => self.overlay = None,
            Msg::Confirm => {
                if let Some(Overlay::Confirm { id, .. }) = self.overlay.take() {
                    self.act(Action::Press(id), false, cx.now);
                }
            }
            Msg::Mask => {
                if let Some(Overlay::Edit {
                    keyboard, secret: true, ..
                }) = &mut self.overlay
                {
                    keyboard.masked = !keyboard.masked;
                }
            }
            Msg::Edit(key) => {
                if let Some(Overlay::Edit { id, keyboard, .. }) = &mut self.overlay {
                    if let Some(event) = keyboard.update(key) {
                        let id = id.clone();
                        self.overlay = None;
                        if let KeyboardEvent::Submit(value) = event {
                            self.act(Action::Set(id, value), false, cx.now);
                        }
                    }
                }
            }
        }
    }

    fn tick(&mut self, cx: &mut Cx) -> bool {
        let mut changed = false;
        let done = self.work.as_ref().and_then(|work| match work.try_recv() {
            Ok(done) => Some(done),
            Err(TryRecvError::Disconnected) => Some(Done {
                failed: None,
                page: Err("the helper stopped".into()),
            }),
            Err(TryRecvError::Empty) => None,
        });
        if let Some(done) = done {
            self.work = None;
            if self.queued.is_empty() {
                self.pending.clear();
                self.working.clear();
            }
            if let Some(error) = done.failed {
                self.error = Some((format!("{}{error}", tr("Failed: ", "失败：")), cx.now));
            }
            self.page = Some(done.page);
            changed = true;
        }
        if self.work.is_none() {
            if let Some(action) = self.queued.pop_front() {
                self.send(Some(action), cx.now);
            } else {
                let refresh = match &self.page {
                    Some(Ok(data)) => data.refresh,
                    _ => 3.0,
                };
                if cx.now - self.asked >= refresh {
                    self.send(None, cx.now);
                }
            }
        }
        if self.error.as_ref().is_some_and(|(_, since)| cx.now - since >= 4.0) {
            self.error = None;
            changed = true;
        }
        changed
    }
}

fn secret_keyboard(keyboard: &Keyboard, hint: &str) -> Element<Msg> {
    use rayui::element::{KeyFace, Widget};
    use rayui::keyboard::Key;
    let strings = Strings::current();
    let mut contents = vec![
        text(&keyboard.title).style(Type::Title),
        field(&keyboard.text, "").masked(keyboard.masked).cursor(true),
    ];
    for (row_index, keys) in keyboard.rows().into_iter().enumerate() {
        let mut cells = Vec::new();
        for (col_index, key) in keys.into_iter().enumerate() {
            let face = match key {
                Key::Char(ch) => KeyFace::Text(ch.to_string()),
                Key::Backspace => KeyFace::Icon(Icon::Backspace),
                Key::Shift => KeyFace::Icon(if keyboard.shift { Icon::ShiftOn } else { Icon::Shift }),
                Key::Symbols => KeyFace::Text(if keyboard.symbols { "ABC" } else { "#+=" }.into()),
                Key::Space => KeyFace::Text(strings.space.into()),
                Key::Done => KeyFace::Text(strings.done.into()),
            };
            let cell = Element::new(Widget::Key {
                face,
                accent: key == Key::Done,
                active: key == Key::Shift && keyboard.shift,
            })
            .width(Size::Fill(key.width()))
            .on_press(Msg::Edit(KeyboardMsg::Key(key)))
            .on_secondary(Msg::Mask, hint)
            .key((row_index, col_index));
            cells.push(if row_index == 1 && col_index == 0 {
                cell.autofocus()
            } else {
                cell
            });
        }
        contents.push(row(cells).gap(8.0).fill_width());
    }
    let sheet = surface(contents).gap(12.0).pad(32.0).fill_width();
    stack([
        Element::new(Widget::Scrim).fill(),
        column([sheet]).fill().justify(Justify::End),
    ])
    .fill()
    .modal()
    .appear()
    .on_text(|input| Msg::Edit(KeyboardMsg::Text(input)))
    .on_back_hint(Msg::Edit(KeyboardMsg::Back), strings.delete)
    .on_tertiary(Msg::Edit(KeyboardMsg::Key(Key::Space)), strings.space)
    .on_menu(Msg::Edit(KeyboardMsg::Key(Key::Done)), strings.done)
}

fn draw_qr(painter: &Painter, bounds: Rect, qr: &Qr) {
    let scale = painter.scale;
    let side = bounds.w.min(bounds.h);
    let module = (side * scale / (qr.width + 8) as f32).floor() / scale;
    let snap = |value: f32| (value * scale).round() / scale;
    let left = snap(bounds.cx() - module * qr.width as f32 / 2.0);
    let top = snap(bounds.cy() - module * qr.width as f32 / 2.0);
    painter.rect(bounds.x, bounds.y, bounds.w, bounds.h, 0.0, rgb(0xffffff));
    for row in 0..qr.width {
        let y = top + row as f32 * module;
        let mut col = 0;
        while col < qr.width {
            if !qr.at(col, row) {
                col += 1;
                continue;
            }
            let start = col;
            while col < qr.width && qr.at(col, row) {
                col += 1;
            }
            painter.rect(
                left + start as f32 * module,
                y,
                (col - start) as f32 * module,
                module,
                0.0,
                rgb(0),
            );
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn seeds_chinese_strings_only_for_zh() {
        assert!(seed_text_for(Strings::EN).is_empty());
        let zh: String = seed_text_for(Strings::ZH).concat();
        for required in [
            "无法读取设置",
            "正在读取设置",
            "退出",
            "显示",
            "隐藏",
            "失败：",
            "重新获取登录二维码",
            "退出 Tailscale 登录？",
        ] {
            for ch in required.chars().filter(|c| !c.is_ascii()) {
                assert!(zh.contains(ch), "missing seeded char {ch:?} from {required:?}");
            }
        }
    }
}
