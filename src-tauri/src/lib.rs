use std::sync::Mutex;
use tauri::Manager;

mod audio;

#[tauri::command]
fn get_rand(min: i32, max: i32) -> i32 {
    rand::random_range(min..=max)
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    #[cfg(target_os = "linux")]
    if std::env::var_os("GDK_BACKEND").is_none() && std::env::var_os("DISPLAY").is_some() {
        unsafe { std::env::set_var("GDK_BACKEND", "x11") };
    }

    tauri::Builder::default()
        .plugin(tauri_plugin_window_state::Builder::new().build())
        .plugin(tauri_plugin_fs::init())
        .setup(|app| {
            app.manage(Mutex::new(audio::MusicState::default()));
            Ok(())
        })
        .plugin(tauri_plugin_store::Builder::new().build())
        .plugin(tauri_plugin_dialog::init())
        .plugin(tauri_plugin_opener::init())
        .invoke_handler(tauri::generate_handler![
            audio::play_audio,
            audio::stop_audio,
            get_rand
        ])
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
