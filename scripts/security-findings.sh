#!/usr/bin/env bash
# Ruft die Findings des GitHub-Workflows "Security" ab und extrahiert die
# Grype-Tabellen sowie die npm-audit-Zusammenfassung aus den Logs der
# fehlgeschlagenen Jobs.
#
#   scripts/security-findings.sh [RUN_ID]
#
# Ohne RUN_ID: letzter abgeschlossener Lauf auf main. Ausgabe auf stdout und
# nach $OUT_DIR/run-<id>.txt, Roh-Logs daneben als run-<id>-job-<jobid>.log.
# Exit 0 auch bei Findings (Abruf, kein Gate); ≠ 0 nur bei Fehlern.
#
# Umgebung: GH (gh-Binary), WORKFLOW (Default security.yml),
#           BRANCH (Default main), OUT_DIR (Default security-reports).
set -euo pipefail

GH="${GH:-gh}"
WORKFLOW="${WORKFLOW:-security.yml}"
BRANCH="${BRANCH:-main}"
OUT_DIR="${OUT_DIR:-security-reports}"
RUN_ID="${1:-}"

die() { echo "security-findings: $*" >&2; exit 1; }

command -v "$GH" >/dev/null 2>&1 || die "gh nicht gefunden ($GH) – 'brew install gh' oder GH=/pfad/zu/gh setzen"
"$GH" auth status >/dev/null 2>&1 || die "gh ist nicht angemeldet – 'gh auth login' ausführen"

if [[ -z "$RUN_ID" ]]; then
	RUN_ID=$("$GH" run list --workflow "$WORKFLOW" --branch "$BRANCH" --status completed \
		--limit 1 --json databaseId --jq '.[0].databaseId // empty')
	[[ -n "$RUN_ID" ]] || die "kein abgeschlossener Lauf von $WORKFLOW auf $BRANCH gefunden"
fi

RUN_JSON=$("$GH" run view "$RUN_ID" \
	--json databaseId,workflowName,headSha,headBranch,event,conclusion,createdAt,url,jobs) \
	|| die "Lauf $RUN_ID nicht gefunden"

mkdir -p "$OUT_DIR"
REPORT="$OUT_DIR/run-$RUN_ID.txt"

# Entfernt das Präfix "<job>\t<step>\t<timestamp> " und ANSI-Farbcodes.
clean_log() {
	cut -f3- | sed -E 's/^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z ?//' | perl -pe 's/\e\[[0-9;]*m//g'
}

# Grype-Tabellen (Kopfzeile "NAME … VULNERABILITY" bis Leerzeile/Log-Marker),
# npm-audit-Zusammenfassung und Fehlerzeilen.
extract_findings() {
	awk '
		/^NAME[[:space:]]+INSTALLED[[:space:]]/ { in_table = 1; print ""; print; next }
		in_table && (/^[[:space:]]*$/ || /^##\[/ || /^\[[0-9]+\]/) { in_table = 0 }
		in_table { print; next }
		/^[0-9]+ vulnerabilit(y|ies) \(/ { print "npm audit: " $0; next }
		/^##\[error\]/ { print; next }
		/ERROR discovered vulnerabilities/ { print; next }
	'
}

{
	jq -r '"Workflow:  \(.workflowName) (\(.event), \(.headBranch))",
	       "Lauf:      \(.databaseId) – \(.conclusion) – \(.createdAt)",
	       "Commit:    \(.headSha[0:7])",
	       "Link:      \(.url)",
	       "",
	       "Jobs:",
	       (.jobs[] | "  - \(.name): \(.conclusion) (\(.databaseId))")' <<<"$RUN_JSON"

	FAILED_JOBS=$(jq -r '.jobs[] | select(.conclusion == "failure") | "\(.databaseId)\t\(.name)"' <<<"$RUN_JSON")
	if [[ -z "$FAILED_JOBS" ]]; then
		echo ""
		echo "Keine fehlgeschlagenen Jobs – keine Findings über dem Schwellwert."
	fi

	while IFS=$'\t' read -r JOB_ID JOB_NAME; do
		[[ -n "$JOB_ID" ]] || continue
		RAW="$OUT_DIR/run-$RUN_ID-job-$JOB_ID.log"
		"$GH" run view --job "$JOB_ID" --log-failed | clean_log >"$RAW"
		echo ""
		echo "════ $JOB_NAME (Job $JOB_ID) ════"
		echo "Roh-Log: $RAW"
		extract_findings <"$RAW"
	done <<<"$FAILED_JOBS"
} | tee "$REPORT"

echo ""
echo "Report: $REPORT"
