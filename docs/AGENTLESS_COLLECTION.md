# Agentless Collection (over SSH)

This lets you monitor drives on a device without installing anything on it, as long as the device ships `smartctl`
(v7+) and allows SSH. It's useful for appliances where firmware updates wipe anything you install, such as a
UniFi UNAS.

The collector runs on another machine and `commands.metrics_smartctl_bin` points at a small wrapper that runs
`smartctl` on the device over SSH. The only change on the device is one line in `authorized_keys`, restricted so
that the key can only run `smartctl`.

This follows the [Manual collector instructions](./INSTALL_MANUAL.md#collector) and assumes you are running a
[hub and spoke deployment](./INSTALL_HUB_SPOKE.md) and already have the web app set up.

Tested with Scrutiny v0.10.0 against a UniFi UNAS Pro (firmware 6.0.19, smartctl 7.4).


### Check the device

SSH into the device and make sure `smartctl` is v7+ and note its path.

```
ssh root@nas.example.lan 'smartctl --version | head -1; command -v smartctl'
```

> NOTE: On a UNAS, SSH and its password are enabled in the UniFi OS settings. The user is `root` and `smartctl` is
> `/usr/sbin/smartctl`.


### Create a key

On the machine that will run the collector, create a key just for this, and pin the device's host key.

```
mkdir -p /opt/scrutiny/remote && chmod 700 /opt/scrutiny/remote
ssh-keygen -t ed25519 -N '' -C scrutiny-remote-collector -f /opt/scrutiny/remote/id_ed25519
ssh-keyscan -t ed25519 nas.example.lan > /opt/scrutiny/remote/known_hosts
```


### Authorize the key (restricted to smartctl)

Add this as one line to `/root/.ssh/authorized_keys` on the device. Replace `ssh-ed25519 AAAA...` with the contents
of `id_ed25519.pub`, and the `/usr/sbin/` path if your `smartctl` lives elsewhere.

```
restrict,command="c=$SSH_ORIGINAL_COMMAND; case $c in smartctl\ *) ;; *) exit 99;; esac; case $c in *[!-a-zA-Z0-9\ /._=]*) exit 98;; esac; exec /usr/sbin/$c" ssh-ed25519 AAAA... scrutiny-remote-collector
```

`restrict` turns off forwarding and the terminal. The forced command only runs commands that start with
`smartctl ` and contain nothing but letters, digits, spaces and `- / . _ =`, so the key can't run a shell or chain
commands.

Check that it works, and that anything else is refused:

```
K="-i /opt/scrutiny/remote/id_ed25519 -o IdentitiesOnly=yes -o UserKnownHostsFile=/opt/scrutiny/remote/known_hosts"
ssh $K root@nas.example.lan 'smartctl --version' >/dev/null; echo $?     # 0
ssh $K root@nas.example.lan 'id' >/dev/null; echo $?                     # 99
ssh $K root@nas.example.lan 'smartctl --version; id' >/dev/null; echo $? # 98
```


### Create the wrapper

Create `/opt/scrutiny/remote/smartctl` and make it executable (`chmod 755`).

```
#!/bin/sh
exec ssh -F /dev/null -i /opt/scrutiny/remote/id_ed25519 \
  -o BatchMode=yes -o IdentitiesOnly=yes -o ConnectTimeout=15 \
  -o StrictHostKeyChecking=yes -o UserKnownHostsFile=/opt/scrutiny/remote/known_hosts \
  root@nas.example.lan smartctl "$@"
```


### Configure the collector

Create `/opt/scrutiny/remote/collector.yaml`.

```
version: 1
host:
  id: nas
api:
  endpoint: http://scrutiny.example.lan:8080
commands:
  metrics_smartctl_bin: /opt/scrutiny/remote/smartctl
```

Download the collector for the machine running it (not the device) from the
[latest Github release](https://github.com/analogj/scrutiny/releases) into `/opt/scrutiny/bin`, then run it once.

```
/opt/scrutiny/bin/scrutiny-collector-metrics run --config /opt/scrutiny/remote/collector.yaml
```

The drives should show up in the dashboard under the host id `nas`.


### Schedule it

Add a cron entry, for example `/etc/cron.d/scrutiny-remote`:

```
25 4 * * * root /opt/scrutiny/bin/scrutiny-collector-metrics run --config /opt/scrutiny/remote/collector.yaml >> /var/log/scrutiny-remote.log 2>&1
```


### Firmware updates

A firmware update can reset `authorized_keys`, and collection fails until the line is added back. To re-add it
automatically, and for notes on device types and missed-upload alerts, see
[Agentless Collection: Auto-Heal](./AGENTLESS_COLLECTION_AUTO_HEAL.md).
