# Agentless Collection: Auto-Heal

This extends [Agentless Collection](./AGENTLESS_COLLECTION.md). Firmware updates on some appliances reset
`/root/.ssh/authorized_keys`. The collector's key is then refused and uploads stop. If the device keeps its SSH
password across updates (a UNAS does: it's a UniFi OS setting), a wrapper script can put the key back before
collecting.

The script checks SSH first, so a missing key gets fixed, or reported as an SSH problem, instead of showing up
as a smartctl error on every drive:

- **Key refused:** logs in once with the password, re-adds the restricted line, retries and reports that it did.
- **Host key changed:** never trusted automatically; reports and stops.
- **Device unreachable, or the re-add failed:** reports and stops.


### Save the password and the key line

Put the device's SSH password in a file only root can read, and the full restricted line from
[Authorize the key](./AGENTLESS_COLLECTION.md#authorize-the-key-restricted-to-smartctl) in another.

```
install -m 600 /dev/null /opt/scrutiny/remote/device_password   # then write the password into it
install -m 600 /dev/null /opt/scrutiny/remote/authorized_key     # then paste the restricted line into it
```


### Create the script

Create `/opt/scrutiny/remote/collect.sh` and make it executable (`chmod 700`). It needs OpenSSH 8.4+ (for
`SSH_ASKPASS_REQUIRE`), and `curl` if you set `WEBHOOK`.

```
#!/bin/sh
set -u
DEV=root@nas.example.lan
DIR=/opt/scrutiny/remote
PASSWORD_FILE=$DIR/device_password   # remove the file to turn auto-heal off
WEBHOOK=""                           # optional: URL that accepts a JSON POST {"title","body"}

notify() { [ -n "$WEBHOOK" ] && curl -fsS -m 20 -o /dev/null -H 'Content-Type: application/json' \
  -d "{\"title\":\"$1\",\"body\":\"$2\"}" "$WEBHOOK"; echo "$1: $2"; }
fail() { notify "Scrutiny remote collector failed" "$1"; exit 1; }
probe() {
  out=$(ssh -F /dev/null -i $DIR/id_ed25519 -o BatchMode=yes -o IdentitiesOnly=yes -o ConnectTimeout=15 \
    -o StrictHostKeyChecking=yes -o UserKnownHostsFile=$DIR/known_hosts $DEV smartctl --version 2>&1); rc=$?
}

probe
if [ $rc -ne 0 ]; then
  case "$out" in
    *"Host key verification failed"*|*"REMOTE HOST IDENTIFICATION HAS CHANGED"*)
      fail "host key changed: verify the device, then update $DIR/known_hosts" ;;
    *"Permission denied"*)
      [ -r "$PASSWORD_FILE" ] || fail "key refused and auto-heal is off (no $PASSWORD_FILE)"
      # ssh reads the password through askpass, so it never appears on a command line
      printf '#!/bin/sh\ncat %s\n' "$PASSWORD_FILE" > $DIR/askpass; chmod 700 $DIR/askpass
      SSH_ASKPASS=$DIR/askpass SSH_ASKPASS_REQUIRE=force DISPLAY=none ssh -F /dev/null -o ConnectTimeout=15 \
        -o PubkeyAuthentication=no -o PreferredAuthentications=keyboard-interactive,password \
        -o NumberOfPasswordPrompts=1 -o StrictHostKeyChecking=yes -o UserKnownHostsFile=$DIR/known_hosts $DEV \
        'umask 077; mkdir -p ~/.ssh && touch ~/.ssh/authorized_keys && l=$(cat) &&
         { grep -qxF "$l" ~/.ssh/authorized_keys || printf "%s\n" "$l" >> ~/.ssh/authorized_keys; }' \
        < $DIR/authorized_key
      probe
      [ $rc -eq 0 ] || fail "key refused and re-adding it failed: $out"
      notify "Scrutiny: SSH key re-added" "The device refused the collector key (firmware update?). It was re-added." ;;
    *) fail "device not reachable over SSH: $out" ;;
  esac
fi

/opt/scrutiny/bin/scrutiny-collector-metrics run --config $DIR/collector.yaml || fail "collector run failed"
```

Then point the cron entry at the script instead of the collector:

```
25 4 * * * root /opt/scrutiny/remote/collect.sh >> /var/log/scrutiny-remote.log 2>&1
```

> NOTE: The key never exists on the device without its restriction: the script writes the full restricted line in
> one step, and only if that exact line is missing, so repeat runs don't add duplicates. It doesn't use
> `ssh-copy-id`, because that installs the plain key, with full root access, and the restriction would have to be
> added afterwards.


## Notes

- **Device types:** on the UNAS, `smartctl --scan` lists the SATA drives as `scsi`, and `--device scsi` returns no
  SMART attributes. Without `--device`, smartctl detects them correctly, and the collector only passes `--device`
  when you set a type under `devices:`. Leave it out unless a drive shows no data; then set `type: sat` for it.
- **Missed-upload alerts:** Scrutiny estimates each drive's upload period from the gaps between uploads, so a few
  manual test runs skew it. Set it explicitly in `scrutiny.yaml` (or `SCRUTINY_NOTIFY_UPLOAD_PERIOD`):

  ```
  notify:
    upload_period: 24h
  ```
- **Several devices:** use one wrapper, `collector.yaml` and `host.id` per device. They can share the key.
- **Containers / Kubernetes:** the same files work in a container or CronJob. Mount the scripts executable, mount
  the key and password as root-only secret files, and use an image that has `ssh`.
