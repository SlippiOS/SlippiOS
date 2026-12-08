extends RefCounted


const Paths := preload("res://services/paths.gd")


static func command() -> String:
	return Paths.cli_command()


static func run(args: Array, read_stderr: bool = true) -> Dictionary:
	var output: Array = []
	var code := OS.execute(command(), PackedStringArray(args), output, read_stderr)
	var text := ""
	for line in output:
		text += str(line)
	var parsed: Variant = JSON.parse_string(text)
	if typeof(parsed) != TYPE_DICTIONARY:
		return {"ok": false, "error": "invalid CLI output (exit %d)" % code}
	return parsed


static func start(args: Array) -> int:
	return OS.create_process(command(), PackedStringArray(args))
