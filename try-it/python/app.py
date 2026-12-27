import tomlkit

doc = tomlkit.parse('name = "unbotch"')
print("it runs:", doc["name"])
