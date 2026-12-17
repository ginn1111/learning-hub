import csv


def report(cli):
    info = cli("show info")
    stats = cli("show stat")
    # Uncomment to inspect both replies.
    # print(info)
    # print(stats)
    # TODO Extract the version and the two server entries.
    return "", {}
