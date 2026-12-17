// Desktop entry, used only for `cargo check` and local UI work; the shipped
// targets are Android and iOS (lib.rs).
#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

fn main() {
    golan_lib::run()
}
