import csv


def report(cli):
    info = cli("show info")
    version = next(line.partition(":")[2].strip() for line in info.splitlines()
                   if line.partition(":")[0].strip() == "Version")
    rows = csv.DictReader(cli("show stat").lstrip("# ").splitlines())
    servers = {}
    for row in rows:
        name = row["svname"]
        if row["pxname"] == "api" and name in ("blue", "green"):
            servers[name] = row["status"], int(row["weight"]), int(row["scur"])
    return version, servers
