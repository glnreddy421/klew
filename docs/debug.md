# Debugging pods

Klew helps you debug a pod with `kubectl debug` without doing the write itself. It builds the command; you run it in your own terminal. Klew stays read-only.

## Build a debug command

1. In **Resources**, open a pod in the inspector.
2. Click **Debug** (the bug icon) in the inspector header.
3. Choose:
   - **Target container**: the container whose processes the debugger should see. It defaults to the first container that is not running and ready, otherwise the first container.
   - **Image**: `nicolaka/netshoot` (network tools), `busybox`, `alpine`, `ubuntu`, or **Bring your own image**.
   - **Debug a copy of the pod**: adds `--copy-to=<pod>-debug`. kubectl creates a new pod from this pod's spec plus the debugger; the original pod is not changed. With it on, **Share the process namespace** adds `--share-processes`.
   - **Shell**: the command run in the debug container, `sh` by default. Words are split on spaces, so `bash -l` works.
4. Click **Copy** and paste the command into a terminal.

Examples:

```bash
kubectl --context kind-dev -n shop debug -it orders-7d9f --image=nicolaka/netshoot --target=app --profile=general -- sh
```

```bash
kubectl --context kind-dev -n shop debug -it orders-7d9f --image=busybox --copy-to=orders-7d9f-debug --share-processes --profile=general -- sh
```

### How the flags combine

- `--target` only works for an ephemeral container. kubectl rejects it together with `--copy-to` ("Use --share-processes instead"), so Klew leaves it out when you debug a copy.
- `--share-processes` only applies to `--copy-to`.
- Klew never passes `-c`. With `--copy-to`, a `-c` name that matches an existing container changes that container instead of adding a debugger. Without `-c`, kubectl picks a free name such as `debugger-x7k2p`.
- `--profile=general` is passed explicitly, because older kubectl versions default to the deprecated `legacy` profile.
- Whether `--target` actually shows the target's processes depends on the container runtime. kubectl warns when it may not.

### Permissions, and why the copy option exists

Starting an ephemeral container is a write to the cluster. It needs permission to patch the `pods/ephemeralcontainers` subresource; permission to patch pods is not enough. An ephemeral container cannot be changed or removed once it is added. It stays in the pod's spec until the pod is deleted, even after it exits.

Debugging a copy needs permission to create pods instead, and leaves the original pod untouched. Delete the copy when you are done (`kubectl -n <ns> delete pod <pod>-debug`).

The dialog shows whether your identity has the permission it needs. Klew checks with a SelfSubjectAccessReview, which asks the API server and changes nothing, the same check it uses before collecting evidence.

## Debug containers page

**Resources → Workloads → Debug containers** lists every ephemeral container on pods you can list, read from `spec.ephemeralContainers` and `status.ephemeralContainerStatuses`:

| Column | Meaning |
| --- | --- |
| Namespace, Pod | Where it runs. Click a row to open the pod in the inspector. |
| Container | The debug container's name. |
| Image | Its image. |
| Target | The container it targets, if any. |
| State | Running, Waiting or Terminated. A container with no status yet shows as Waiting. |
| Started | When it started. |
| Exit / reason | Exit code and reason for terminated containers, or the waiting reason. |

Finished containers are listed too, because they stay on the pod until it is deleted. Filter by namespace, state or name; the header shows how many rows match.

The page reloads when you change context or namespaces, every 30 seconds while the window is visible, and when you click refresh.

Limits:

- Klew first lists pods in all namespaces. If you may not, it lists the namespaces in your browse scope instead and names the ones it could not list.
- Pods are read in pages of 500, and the scan stops after 20,000 pods with a note. At most 500 rows are shown.
- Waiting and termination messages are masked (best effort) and shortened.
