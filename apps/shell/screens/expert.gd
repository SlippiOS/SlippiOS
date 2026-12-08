extends "res://screens/screen.gd"

const Paths := preload("res://services/paths.gd")


func present() -> void:
	clear()
	title("EXPERT TOOLS", 44)
	if Paths.app_mode():
		if app.native_build():
			label("Dolphin tools are disabled in the native build. Use Native settings instead.", 0.7)
			button("Native settings", app.open_native_settings)
			button("Back", app.show_settings)
			focus()
			return
		label("Use Dolphin's own GUI for settings not exposed here.", 0.7)
		button("Open Dolphin GUI", app.open_dolphin_settings)
		button("Back", app.show_settings)
		focus()
		return
	label("These tools can change the system. Use them with care.", 0.7)

	section("Tools")
	button("Open Dolphin GUI", app.open_dolphin_settings)
	button("Terminal", app.open_terminal)
	button("Text editor", app.open_editor)

	section("Display")
	button("Custom display mode", app.show_custom_mode)

	button("Back", app.show_settings)
	focus()


func back() -> void:
	app.show_settings()
