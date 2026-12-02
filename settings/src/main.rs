mod app;
mod helper;
mod page;

pub const HELPER: &str = "bin/tailscale-service";

fn main() {
    if std::env::var_os("GIZLET_WINDOW").is_none() {
        std::env::set_var("GIZLET_WINDOW", "640x480");
    }
    if std::env::var_os("RAYUI_SCRIPT").is_none() {
        if let Ok(script) = std::env::var("TAILSCALE_SETTINGS_SCRIPT") {
            let mut steps = Vec::new();
            for command in script.split(';').map(str::trim).filter(|s| !s.is_empty()) {
                steps.push(match command.split_whitespace().collect::<Vec<_>>().as_slice() {
                    ["press", button] => (*button).to_owned(),
                    ["shot", path] => format!("shot:{path}"),
                    ["wait", frames] => format!("wait:{frames}"),
                    ["quit"] => "quit".to_owned(),
                    _ => panic!("invalid TAILSCALE_SETTINGS_SCRIPT command: {command}"),
                });
            }
            std::env::set_var("RAYUI_SCRIPT", steps.join(","));
        }
    }
    rayui::run(app::Settings::new(helper::helper_path()));
}
