# Transitional Directory Notice

`internal/kernel/` is legacy substrate code from the mixed design.
It is not the target architecture for the rewritten memory-service repository.

Rules:
- do not land new memory-service logic here
- do not treat this directory as the long-term canonical home of plugin supervision
- extract or isolate substrate responsibilities toward `plugin-kernel`

If a change belongs to kernel supervision, restart semantics, heartbeat substrate behavior, or executable plugin ABI ownership, it probably belongs in `plugin-kernel`, not here.
