def deploy(ops):
    """Return abort, rollback, timeout, or success."""
    if not ops.ready("green"):
        return "abort"
    # TODO Promote, check the release, and retire blue only when safe.
    return "abort"
