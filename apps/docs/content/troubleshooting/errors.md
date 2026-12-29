---
title: "Error messages"
description: "Every Gaia error message with its cause and its fix."
---

# Error messages

Every Gaia error message with its cause and its fix.

## All errors

| Message | Printed by | Cause | Fix |
| --- | --- | --- | --- |
| `daemon is locked` [daemon-locked](#daemon-locked) | daemon | The daemon is running but has not been unlocked, so it cannot decrypt anything. | Unlock it with `gaia unlock`. [More about this](/troubleshooting/database.unlocked). |
