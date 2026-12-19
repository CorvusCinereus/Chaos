use std::{fs::File, sync::{Mutex, mpsc::{self, Sender}}, time::Duration};
use tauri::{AppHandle, Emitter, State};

#[derive(Default)]
pub struct MusicState {
    tx: Option<Sender<()>>
}

#[tauri::command]
pub fn play_music(app: AppHandle, state: State<'_, Mutex<MusicState>>, file: &str) -> Result<(), String> {
    let mut state = state.lock().map_err(|e| e.to_string())?;
    let (tx, rx) = mpsc::channel();
    state.tx = Some(tx);

    let file = file.to_string();
    std::thread::spawn(move || {
        let handle = rodio::DeviceSinkBuilder::open_default_sink()
        .expect("open default audio stream");
        let player = rodio::Player::connect_new(&handle.mixer());
        let file = File::open(file).expect("open file");
        let source = rodio::Decoder::try_from(file).unwrap();
        player.append(source);
        player.play();

        while let Err(_) = rx.try_recv() && !player.empty() {
            std::thread::sleep(Duration::from_secs(1));
        }

        let _ = app.emit("change_gif", "/chaos/gif/normal.gif");
    });
    Ok(())
}

#[tauri::command]
pub fn stop_music(state: State<'_, Mutex<MusicState>>) {
    let state = state.lock().unwrap();
    if let Some(tx) = &state.tx {
        let _ = tx.send(());
    }
}