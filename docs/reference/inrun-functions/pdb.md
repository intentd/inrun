# PodDisruptionBudget

Read a PodDisruptionBudget the way a node drain meets it: how many pods may be evicted now, and whether the budget can never allow an eviction.

## Reference

| Function | Description |
|----------|-------------|
| [`pdbBlocksDrain`](#pdbblocksdrain) | Reports whether the budget can never allow an eviction, so a node drain waits forever: maxUnavailable 0 or 0%, minAvailable 100%, or a minAvailable at or above the pods it covers (status.expectedPods; a percentage rounds up, so 60% of one pod is one). |
| [`pdbDisruptionsAllowed`](#pdbdisruptionsallowed) | Returns how many of the budget's pods may be evicted now (status.disruptionsAllowed). |

## Functions

### pdbBlocksDrain

`pdbBlocksDrain` reports whether the budget can never allow an eviction, so a node drain waits forever: maxUnavailable 0 or 0%, minAvailable 100%, or a minAvailable at or above the pods it covers (status.expectedPods; a percentage rounds up, so 60% of one pod is one). The usual upgrade-blocker: minAvailable equal to the replica count.

```text
{{ pdbBlocksDrain .pdb }}  → true
```

### pdbDisruptionsAllowed

`pdbDisruptionsAllowed` returns how many of the budget's pods may be evicted now (status.disruptionsAllowed). 0 blocks every voluntary eviction, a node drain's included, until more pods are healthy.

```text
{{ pdbDisruptionsAllowed .pdb }}  → 0
```
