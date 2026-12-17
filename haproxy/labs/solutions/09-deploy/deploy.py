def deploy(ops):
    if not ops.ready("green"):
        return "abort"

    ops.weight("green", 100)
    ops.weight("blue", 0)
    if not ops.smoke():
        ops.weight("blue", 100)
        ops.weight("green", 0)
        return "rollback"

    if not ops.wait_empty("blue"):
        return "timeout"
    ops.stop("blue")
    return "success"
