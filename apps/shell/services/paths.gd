extends RefCounted


const DEFAULT_DATA := "/data"


static func data_dir() -> String:
	var configured := OS.get_environment("SLIPPIOS_DATA")
	return configured if configured != "" else DEFAULT_DATA


static func system_path(name: String) -> String:
	return data_dir().path_join("system").path_join(name)


static func app_mode() -> bool:
	return OS.get_environment("SLIPPIOS_MODE") == "app"


static func cli_command() -> String:
	var configured := OS.get_environment("SLIPPIOS_CLI")
	return configured if configured != "" else "slippios"
