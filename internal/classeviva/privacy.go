package classeviva

import (
	"regexp"
	"strings"
)

// Privacy boundary
//
// ClasseViva payloads are decoded locally and are NEVER forwarded to the MCP
// agent (and therefore to the LLM provider behind it) as-is. Every JSON
// payload that reaches a tool passes through projectForAgent first, which
// applies a per-endpoint allowlist (fail-closed): a field is forwarded only
// when its normalized name is explicitly listed for that endpoint.
//
// The ClasseViva API is undocumented and its payloads change without notice,
// so a denylist-only filter would be fragile: any new field Spaggiari adds
// (a name, a code, a photo) would silently leak. The allowlist inverts that
// risk: unknown fields are dropped by default, including fields the project
// has never seen.
//
// A denylist still runs on top of the allowlist as defence in depth, and
// string values that survive are scrubbed of the account's own identifiers
// (UID, student ID, password), of Italian fiscal codes and of e-mail
// addresses. Credentials and raw payloads stay inside this local process.

const redactedMarker = "[omesso]"

var (
	fiscalCodePattern = regexp.MustCompile(`(?i)\b[A-Z]{6}[0-9]{2}[A-Z][0-9]{2}[A-Z][0-9]{3}[A-Z]\b`)
	emailPattern      = regexp.MustCompile(`(?i)\b[A-Z0-9._%+\-]+@[A-Z0-9.\-]+\.[A-Z]{2,}\b`)
)

// containerKeys are the wrapper keys that may hold collections of records.
// They are traversed even when they are not part of a record, so the filter
// does not depend on the exact top-level shape of a response. Any other key
// of a pure wrapper object is dropped.
var containerKeys = fieldSet(
	"lessons", "agenda", "events", "absences", "items", "bacheca",
	"didacticts", "didactics", "folders", "contents", "attachments",
	"homeworks", "notices", "noticeboard", "materials", "results",
	"data", "records", "entries", "list",
)

// Fields forwarded to the agent, per endpoint. Everything else is dropped:
// teacher/author names and IDs, class descriptions, school codes, student
// identifiers, absence justification reasons, private teacher/student
// messages, file-link arrays the agent has no tool to open, and any field
// the API may add in the future. Download tools still return the IDs they
// need (pubId, contentId, attachNum); file bytes go to disk, never to MCP.
var (
	lessonsFields = fieldSet(
		"evtCode", "evCode", "evtDate", "evDate", "evtHPos", "evHPos",
		"evtDuration", "evDuration", "evtDatetimeBegin", "evtDatetimeEnd",
		"subjectCode", "subjectDesc", "subject", "lessonType", "lessonArg",
		"lessonArguments", "arguments", "argument", "topic",
		"evRoom", "room", "classroom", "aula",
		"notes", "note", "isFullDay", "date", "time", "duration",
	)
	agendaFields = fieldSet(
		"evtCode", "evCode", "evtType", "eventType", "type",
		"evtDate", "evDate", "date",
		"evtDatetimeBegin", "evtDatetimeEnd", "datetimeBegin", "datetimeEnd",
		"isFullDay", "notes", "note", "evNotes",
		"subjectCode", "subjectDesc", "subject",
		"homeworkDesc", "assignmentDate", "expiryDate",
		"assignFrom", "assignTo", "evRoom", "room", "aula",
		"title", "titolo", "description",
	)
	homeworkFields = fieldSet(
		"homeworkDesc", "description", "desc",
		"assignmentDate", "assignmentTime", "expiryDate", "expiryTime",
		"subjectDesc", "subjectCode", "subject",
		"homeworkDone", "homeworkMarkedDone", "newMessages",
		"evtCode", "evCode",
	)
	absenceFields = fieldSet(
		"evtCode", "evCode", "evtDate", "evDate", "date",
		"evtHPos", "evHPos", "hourPos",
		"isJustified", "justified", "webJustifStatus", "status",
	)
	noticeFields = fieldSet(
		"pubId", "publicationId", "eventCode", "evtCode", "evCode",
		"pubDT", "publicationDate", "date",
		"readStatus", "isRead", "read",
		"cntValidFrom", "cntValidTo", "cntValidInRange", "cntStatus",
		"cntTitle", "cntNum", "cntCategory", "cntHasAttach", "cntHasChanged",
		"needReply", "needJoin", "needFile", "needSign",
		"title", "titolo", "text", "content", "body", "category",
		"validFrom", "validTo",
		"attachments", "attachNum",
	)
	didacticsFields = fieldSet(
		"folders", "contents",
		"folderName", "folderDesc", "contentId", "contentName",
		"objectType", "shareDT", "lastShareDT", "title", "fileName",
	)
)

// deniedExactKeys and deniedSubstrings are a safety net on top of the
// allowlists: even if a future allowlist entry collided with a personal
// field, these names never reach the agent. Normalization removes case,
// underscores, dashes and spaces, so "first_name", "FirstName" and
// "first-name" all match.
var deniedExactKeys = fieldSet(
	"ident", "uid", "usrid", "userid", "username", "accountid",
	"accountinfo", "personalinfo", "profile", "card",
	"datanascita", "luogonascita", "placeofbirth",
	"codfisc", "codicefiscale",
	"schcode", "schname", "schcity", "schprov", "schdedication",
	"miurschoolcode", "miurdivisioncode",
	"schoolname", "schoolcity", "schoolid", "schoolcode",
	"classcode", "classid", "classeid", "classeident",
	"nome", "cognome", "studente", "alunno", "matricola",
	"passwd", "pwd", "secret", "apikey", "sessionid", "session",
	"cookie", "authstring", "token",
	"phone", "phonenumber", "cellulare", "mobilephone",
	"address", "indirizzo", "residenza", "domicilio", "residence", "domicile",
	"photo", "avatar", "picture", "photourl", "thumbnail",
	"justifreasoncode", "justifreasondesc", "justificationreason",
	"reason", "mother", "father", "guardianlist", "recipients", "destinatari",
	"participants", "attendees", "partecipanti",
)

var deniedSubstrings = []string{
	"firstname", "lastname", "surname", "fullname",
	"birthdate", "fiscalcode", "password",
	"author", "teacher", "student",
	"parent", "guardian", "mother", "father",
	"classdesc", "schoolcode",
	"email", "telephone", "cellphone",
	"grade", "voto", "average",
	"justifreason", "motiv",
}

func normalizeKey(key string) string {
	var b strings.Builder
	b.Grow(len(key))
	for _, r := range key {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r - 'A' + 'a')
		}
	}
	return b.String()
}

func fieldSet(names ...string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[normalizeKey(name)] = true
	}
	return set
}

func isDeniedKey(normalized string) bool {
	if deniedExactKeys[normalized] {
		return true
	}
	for _, sub := range deniedSubstrings {
		if strings.Contains(normalized, sub) {
			return true
		}
	}
	return false
}

// projectForAgent returns a copy of value containing only the fields the
// agent may see for the endpoint identified by allowed. Maps that hold at
// least one allowed field are treated as records and projected; pure
// wrapper maps are traversed only through known container keys (or their
// container values are dropped), so unexpected branches of a payload do
// not leak. Scalars under allowed keys are kept; strings are scrubbed.
func (c *Client) projectForAgent(value any, allowed map[string]bool) any {
	switch v := value.(type) {
	case map[string]any:
		if isRecord(v, allowed) {
			out := make(map[string]any, len(v))
			for key, item := range v {
				normalized := normalizeKey(key)
				if isDeniedKey(normalized) || !allowed[normalized] {
					continue
				}
				out[key] = c.projectForAgent(item, allowed)
			}
			return out
		}
		out := make(map[string]any, len(v))
		for key, item := range v {
			normalized := normalizeKey(key)
			if isDeniedKey(normalized) || !containerKeys[normalized] {
				continue
			}
			switch item.(type) {
			case map[string]any, []any:
				out[key] = c.projectForAgent(item, allowed)
			}
		}
		return out
	case []any:
		out := make([]any, 0, len(v))
		for _, item := range v {
			out = append(out, c.projectForAgent(item, allowed))
		}
		return out
	case string:
		return c.scrubString(v)
	default:
		return v
	}
}

func isRecord(value map[string]any, allowed map[string]bool) bool {
	for key := range value {
		normalized := normalizeKey(key)
		if allowed[normalized] && !isDeniedKey(normalized) {
			return true
		}
	}
	return false
}

// scrubString removes this account's own identifiers and common personal
// data patterns from a free-text value that the allowlist deliberately
// keeps (homework text, lesson topics, notice titles). Free text written
// by a teacher may still mention a name in prose; the filter cannot prove
// that away, so the residual risk is documented rather than hidden.
func (c *Client) scrubString(value string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(value)), "data:") {
		return redactedMarker
	}
	result := value
	for _, secret := range []string{c.uid, c.student, c.password} {
		// Very short identifiers would mangle ordinary text (every "1"
		// in a homework exercise); real ClasseViva IDs are far longer.
		if len(secret) < 4 {
			continue
		}
		pattern := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(secret))
		result = pattern.ReplaceAllString(result, redactedMarker)
	}
	result = fiscalCodePattern.ReplaceAllString(result, redactedMarker)
	result = emailPattern.ReplaceAllString(result, redactedMarker)
	return result
}
