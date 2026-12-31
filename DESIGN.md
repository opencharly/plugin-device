# DESIGN.md — plugin-device: the type `device`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the capability type `device`, which this repository serves. Its rules have ids of their own,
`D-DEVICE-<n>`.

**D-DEVICE-1 The capability type `device` is a hardware interface of the host, such as `kvm`, that a node
is given.** A node names it under `need:` or `use:`; a deployment is given no device that nothing in it
names, and a lease names that one device only. The words name the host's device, each with the path a Linux
host serves it at: `kvm` (`/dev/kvm`), `render` (`/dev/dri`), `fuse` (`/dev/fuse`), `tun` (`/dev/net/tun`),
`vhost_net` (`/dev/vhost-net`), `vsock` (`/dev/vsock`), `hwrng` (`/dev/hwrng`) and `kfd` (`/dev/kfd`).

**D-DEVICE-2 Under `need:`, the deployment does not start on a host without the device; under `use:`, it
starts without it.**

**D-DEVICE-3 Deployments share a device, unless the driver takes it away from the host, as `libvirt` and
`qemu` do; an entry with `exclusive: true` has it alone while its deployment runs.** `exclusive` belongs to
a leasable type only, and no other type has the field: core leases the resource at the stricter of the
entry's mode and the mechanism's, a conflicting request is a `conflict` before anything is realized or
started, naming every holder, and charly never stops a holder for another deployment.

## Shapes

`schema/device.cue` holds `#DeviceType` with its `key`, `need`, `use` and `lease`, and `_device`, the rows of
the words with their host paths.
