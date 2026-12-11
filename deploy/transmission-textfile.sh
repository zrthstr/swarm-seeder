#!/usr/bin/env bash
set -u

OUTDIR="${1:-${TEXTFILE_DIR:-/var/lib/node_exporter/textfile_collector}}"
URL="${TRANSMISSION_URL:-http://127.0.0.1:9091/transmission/rpc}"
AUTH=()
[ -n "${TRANSMISSION_AUTH:-}" ] && AUTH=(-u "$TRANSMISSION_AUTH")

SID=$(curl -s "${AUTH[@]}" -D - -o /dev/null "$URL" | tr -d '\r' | awk -F': ' '/X-Transmission-Session-Id/{print $2}')
HDR=(-H "X-Transmission-Session-Id: $SID")
STATS=$(curl -s "${AUTH[@]}" "${HDR[@]}" -d '{"method":"session-stats"}' "$URL")
TG=$(curl -s "${AUTH[@]}" "${HDR[@]}" -d '{"method":"torrent-get","arguments":{"fields":["status","percentDone","rateUpload","rateDownload","sizeWhenDone","leftUntilDone"]}}' "$URL")

if [ -z "$STATS" ] || [ -z "$TG" ]; then
	echo "transmission-textfile: RPC query failed, leaving previous textfile intact" >&2
	exit 1
fi

one(){ echo "$1" | tr ',{}' '\n' | grep "\"$2\"" | grep -oE '[0-9]+' | head -1; }
US=$(one "$STATS" uploadSpeed); US=${US:-0}
DS=$(one "$STATS" downloadSpeed); DS=${DS:-0}
CUP=$(echo "$STATS" | tr ',{}' '\n' | grep uploadedBytes | grep -oE '[0-9]+' | head -1); CUP=${CUP:-0}
CDN=$(echo "$STATS" | tr ',{}' '\n' | grep downloadedBytes | grep -oE '[0-9]+' | head -1); CDN=${CDN:-0}

STATUSES=$(echo "$TG" | grep -oE '"status":[0-9]+' | grep -oE '[0-9]+$')
cnt(){ echo "$STATUSES" | awk -v s="$1" '$1==s{n++}END{print n+0}'; }
SEED=$(cnt 6); DL=$(cnt 4); QDL=$(cnt 3); QSEED=$(cnt 5); PAUSE=$(cnt 0)
VERIFY=$(( $(cnt 1) + $(cnt 2) ))
FIN=$(echo "$TG" | grep -oE '"percentDone":[0-9.]+' | grep -oE '[0-9.]+$' | awk '$1>=1{n++}END{print n+0}')
SZ=$(echo "$TG" | grep -oE '"sizeWhenDone":[0-9]+' | grep -oE '[0-9]+$' | awk '{s+=$1}END{printf "%d",s+0}')
LEFT=$(echo "$TG" | grep -oE '"leftUntilDone":[0-9]+' | grep -oE '[0-9]+$' | awk '{s+=$1}END{printf "%d",s+0}')
HAVE=$(( SZ - LEFT ))
ACT=$(paste -d' ' <(echo "$TG" | grep -oE '"rateUpload":[0-9]+' | grep -oE '[0-9]+$') <(echo "$TG" | grep -oE '"rateDownload":[0-9]+' | grep -oE '[0-9]+$') | awk '$1>0||$2>0{n++}END{print n+0}')
NOW=$(date +%s)

mkdir -p "$OUTDIR"
TMP=$(mktemp "$OUTDIR/transmission.prom.XXXXXX")
cat > "$TMP" <<EOF
# HELP transmission_up_speed_bytes Current aggregate upload speed in bytes per second.
# TYPE transmission_up_speed_bytes gauge
transmission_up_speed_bytes $US
# HELP transmission_down_speed_bytes Current aggregate download speed in bytes per second.
# TYPE transmission_down_speed_bytes gauge
transmission_down_speed_bytes $DS
# HELP transmission_uploaded_bytes_total Cumulative uploaded bytes.
# TYPE transmission_uploaded_bytes_total counter
transmission_uploaded_bytes_total $CUP
# HELP transmission_downloaded_bytes_total Cumulative downloaded bytes.
# TYPE transmission_downloaded_bytes_total counter
transmission_downloaded_bytes_total $CDN
# HELP transmission_torrents Torrent count by state.
# TYPE transmission_torrents gauge
transmission_torrents{state="seeding"} $SEED
transmission_torrents{state="downloading"} $DL
transmission_torrents{state="queued_dl"} $QDL
transmission_torrents{state="queued_seed"} $QSEED
transmission_torrents{state="verifying"} $VERIFY
transmission_torrents{state="paused"} $PAUSE
# HELP transmission_torrents_finished Torrents at 100 percent complete.
# TYPE transmission_torrents_finished gauge
transmission_torrents_finished $FIN
# HELP transmission_torrents_active Torrents transferring right now.
# TYPE transmission_torrents_active gauge
transmission_torrents_active $ACT
# HELP transmission_content_bytes Content bytes by kind.
# TYPE transmission_content_bytes gauge
transmission_content_bytes{kind="total"} $SZ
transmission_content_bytes{kind="left"} $LEFT
transmission_content_bytes{kind="have"} $HAVE
# HELP transmission_textfile_timestamp_seconds Unix time this textfile was written.
# TYPE transmission_textfile_timestamp_seconds gauge
transmission_textfile_timestamp_seconds $NOW
EOF
chmod 0644 "$TMP"
mv "$TMP" "$OUTDIR/transmission.prom"
