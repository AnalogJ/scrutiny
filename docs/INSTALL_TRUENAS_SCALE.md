# TrueNAS SCALE Install

This runs the collector on TrueNAS SCALE and reports to a Scrutiny web app on another machine. It assumes you are
running a [hub and spoke deployment](./INSTALL_HUB_SPOKE.md) and already have the web app set up.

TrueNAS SCALE updates replace the system disk, so a collector installed under `/usr/local` or `/opt` is gone after
an update. Here everything lives in one TrueNAS cron job and a small dataset, which both survive updates. The cron
command is the whole install: each run re-downloads the collector if it is missing or doesn't match the pinned
SHA-256 (a bad download never replaces a good binary), rewrites the config, rotates the log and collects.

- Set up entirely in the web UI (or the TrueNAS API). No SSH needed.
- The log moves to `collector.log.1` once it passes 1 MiB.
- The dataset has a 1 GiB quota, which leaves ample space for the binary and logs.
- Optionally skips virtual disks, to avoid smartctl errors when TrueNAS runs as a VM.

Two things to know:

- A failed run doesn't raise a TrueNAS alert. It prints one line to standard error, which TrueNAS emails to root if email
  is configured (System → General Settings → Email, and an email address on the root user). You can also send it to a webhook (see below).
- It uses about 16 MB of your pool, mostly the collector binary.

Tested with Scrutiny v0.10.0 on TrueNAS SCALE 25.10 (running as a VM).


### Create a dataset

Create a dataset for the collector, e.g. `tank/scrutiny`, and set a quota of 1 GiB
(Datasets → Add Dataset → Advanced Options → Quota).


### Create the cron job

Go to System → Advanced Settings → Cron Jobs → Add, and set:

- Description: `Scrutiny collector`
- Command: the line below
- Run As User: `root`
- Schedule: daily, e.g. `20 4 * * *`
- Hide Standard Output: on
- Hide Standard Error: **off**, so failures are emailed

```
V=v0.10.0; S=d1d5180b10b2c183670c931c38ae149544627a0525640664b754d3a0fc48a5ad; D=/mnt/tank/scrutiny; B=$D/scrutiny-collector-metrics; L=$D/collector.log; W=''; f() { echo "Scrutiny: $1" >&2; [ -n "$W" ] && curl -s -m 20 -o /dev/null -d "title=Scrutiny TrueNAS collector failed" --data-urlencode "body=$1" "$W"; exit 1; }; [ -f $L ] && [ "$(stat -c %s $L)" -gt 1048576 ] && mv -f $L $L.1; printf 'version: 1\nhost: {id: truenas}\napi: {endpoint: http://scrutiny.example.lan:8080}\ndevices: [{device: /dev/xvda, ignore: true}]\n' > $D/collector.yaml; if ! echo "$S  $B" | sha256sum -c >/dev/null 2>&1; then rm -f $B.new; if curl -fsSL -o $B.new https://github.com/AnalogJ/scrutiny/releases/download/$V/scrutiny-collector-metrics-linux-amd64 && echo "$S  $B.new" | sha256sum -c >/dev/null 2>&1; then chmod 755 $B.new && mv -f $B.new $B; else rm -f $B.new; f "download/checksum failed ($V)"; fi; fi; $B run --config $D/collector.yaml >> $L 2>&1 || f "run failed, see $L"
```

Before saving, change:

- `D=/mnt/tank/scrutiny` to your dataset's path
- the `endpoint:` to your Scrutiny web app
- for a newer release, `V` to the version and `S` to the SHA-256 of its `scrutiny-collector-metrics-linux-amd64`
  asset on the [releases page](https://github.com/AnalogJ/scrutiny/releases)
- if TrueNAS isn't a VM, remove `devices: [{device: /dev/xvda, ignore: true}]\n`, or list the disks you want
  skipped there

> NOTE: TrueNAS limits a cron command to 1024 characters. The line above is about 970. A long endpoint or webhook
> URL can push it over, and TrueNAS then refuses to save the job ("String should have at most 1024 characters").

Click **Run Now**. The drives should show up in the dashboard under the host id `truenas`, and the log is in
`/mnt/tank/scrutiny/collector.log`.


### Failure notifications (optional)

To be told about a failed run without relying on email, set `W` to a URL that accepts a POST with the form fields
`title` and `body`, for example an [Apprise API](https://github.com/caronc/apprise-api) `/notify/<key>` URL:

```
W='http://apprise.example.lan:8000/notify/scrutiny'
```


### Using the API instead of the UI

The same setup through the TrueNAS API (e.g. `midclt call` in the web UI's shell, or any JSON-RPC client):

```
pool.dataset.create  {"name": "tank/scrutiny", "quota": 1073741824}
cronjob.create       {"description": "Scrutiny collector", "command": "<the line above>", "user": "root",
                      "enabled": true, "stdout": false, "stderr": true,
                      "schedule": {"minute": "20", "hour": "4", "dom": "*", "month": "*", "dow": "*"}}
```


### Without a dataset

To use no pool space at all, change `D=/mnt/tank/scrutiny;` to `D=/tmp/scrutiny; mkdir -p $D;`. The collector
is then downloaded again (about 15 MB) whenever `/tmp` has been cleared, so those runs need GitHub to be reachable,
and the log doesn't survive a reboot.
