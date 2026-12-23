# plugin-device

The capability type `device`: a hardware interface of the host, such as `kvm`, that a node is given.

## What it provides

- `type:device` — an entry of `need:` or `use:` that names a device. A deployment is given no device that
  nothing in it names.

## Use it

A repository that names the type declares this plugin in its `charly.yml`, unless its charly has the type built in:

```yaml
plugin:
  device: '@github.com/opencharly/plugin-device:<release>'
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-device/tags). Without the
declaration, `charly box validate` answers that no plugin serves the type.

A node then names the devices it is given:

```yaml
emulator:
  description: Runs virtual machines, and draws their screens.
  need:
    device:
      kvm: {}
  use:
    device:
      render: {exclusive: true}
```

- Under `need:`, the deployment does not start on a host without the device. Under `use:`, it starts without it.
- Deployments share a device, unless the driver takes it away from the host, as `libvirt` and `qemu` do. With
  `exclusive: true`, one deployment has it alone while it runs.

| Name | Device |
|---|---|
| `kvm` | hardware virtualization |
| `render` | the graphics card, for rendering |
| `fuse` | file systems that run as a program |
| `tun` | virtual network interfaces |
| `vhost_net` | fast networking for virtual machines |
| `vsock` | sockets between a virtual machine and its host |
| `hwrng` | the hardware random number generator |
| `kfd` | computing on AMD graphics cards |

A whole graphics card for computing is the type `gpu`.

`charly box validate`, run in the repository's root, checks how the entries are written.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-device/plugin-device/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
