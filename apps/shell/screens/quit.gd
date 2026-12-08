extends "res://screens/screen.gd"

const Paths := preload("res://services/paths.gd")


func present() -> void:
	clear()
	title("QUIT", 44)
	if Paths.app_mode():
		label("Close Slippi Hub and return to the desktop.", 0.8)
		button("Quit", app.quit_shell)
		button("Cancel", app.show_menu)
		focus()
		return
	label("Power off the console, or leave the desktop running.", 0.8)
	button("Power off", _poweroff)
	if app.expert_enabled():
		button("Quit shell", _quit_shell)
	button("Cancel", app.show_menu)
	focus()


func _poweroff() -> void:
	clear()
	title("POWERING OFF", 44)
	var status := label("You can unplug the drive when the screen goes dark.", 0.8)
	await app.get_tree().process_frame
	var result := cli(["poweroff"])
	if not result.get("ok", false):
		status.text = str(result.get("error", "Could not power off."))
		button("Back", app.show_menu)
		focus()


func _quit_shell() -> void:
	clear()
	title("QUITTING SHELL", 44)
	label("The desktop will stay running. Use the Openbox menu to restart the shell.", 0.8)
	await app.get_tree().process_frame
	app.quit_shell()


func back() -> void:
	app.show_menu()
