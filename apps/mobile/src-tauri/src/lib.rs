//! Golan's native shell. Every feature lives in the Svelte app; this file
//! only wires the plugins it calls (spec §11, ADR 0012).

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    let app = tauri::Builder::default()
        .plugin(tauri_plugin_opener::init())
        .plugin(tauri_plugin_deep_link::init())
        .plugin(tauri_plugin_os::init())
        .plugin(tauri_plugin_haptics::init())
        .plugin(tauri_plugin_notifications::init());

    // The camera scanner exists only on phones.
    #[cfg(mobile)]
    let app = app.plugin(tauri_plugin_barcode_scanner::init());

    app.run(tauri::generate_context!())
        .expect("error while running the Golan app");
}
