use std::{
    fs::File,
    sync::{
        Mutex,
        mpsc::{self, Sender},
    },
    time::Duration,
};
use tauri::{AppHandle, Emitter, State};

#[derive(Default)]
pub(crate) struct MusicState {
    tx: Option<Sender<()>>,
    playing: bool,
}

#[tauri::command]
pub(crate) fn play_audio(
    app: AppHandle,
    state: State<'_, Mutex<MusicState>>,
    file: &str,
) -> Result<(), String> {
    let mut state = state.lock().map_err(|e| e.to_string())?;

    if state.playing
        && let Some(tx) = &state.tx
    {
        let _ = tx.send(());
    }
    state.playing = false;

    let (tx, rx) = mpsc::channel();
    state.tx = Some(tx);

    let file = file.to_string();
    std::thread::spawn(move || {
        let handle =
            rodio::DeviceSinkBuilder::open_default_sink().expect("open default audio stream");
        let player = rodio::Player::connect_new(&handle.mixer());
        let file = File::open(file).expect("open file");
        let source = rodio::Decoder::try_from(file).unwrap();
        player.append(source);
        player.play();

        while let Err(_) = rx.try_recv()
            && !player.empty()
        {
            std::thread::sleep(Duration::from_secs_f32(0.5));
        }

        let _ = app.emit("music_finished", ());
    });
    Ok(())
}

#[tauri::command]
pub(crate) fn stop_audio(state: State<'_, Mutex<MusicState>>) {
    let mut state = state.lock().unwrap();
    if let Some(tx) = &state.tx {
        let _ = tx.send(());
    }
    state.playing = false;
}
