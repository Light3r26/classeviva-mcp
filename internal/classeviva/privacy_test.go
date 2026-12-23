package classeviva

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// newPrivacyTestClient serves one fixed JSON body for every authenticated
// GET, emulating a ClasseViva payload that mixes school data the agent
// needs with personal data it must never see.
func newPrivacyTestClient(body string) *Client {
	return &Client{
		uid:      "S12345678A",
		password: "test-only-password",
		student:  "12345678",
		http: &http.Client{Transport: absenceTestTransport(func(req *http.Request) (*http.Response, error) {
			responseBody := body
			if strings.HasSuffix(req.URL.Path, "/auth/login") {
				responseBody = `{"token":"test-token"}`
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(responseBody)),
				Request:    req,
			}, nil
		})},
	}
}

func agentJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal agent-facing result: %v", err)
	}
	return string(data)
}

func assertRedacted(t *testing.T, value any, forbidden ...string) string {
	t.Helper()
	serialized := agentJSON(t, value)
	for _, needle := range forbidden {
		if strings.Contains(serialized, needle) {
			t.Fatalf("agent-facing result leaks %q:\n%s", needle, serialized)
		}
	}
	return serialized
}

func assertKept(t *testing.T, serialized string, wanted ...string) {
	t.Helper()
	for _, needle := range wanted {
		if !strings.Contains(serialized, needle) {
			t.Fatalf("agent-facing result is missing %q:\n%s", needle, serialized)
		}
	}
}

func TestLessonsRedactTeacherClassAndStudentIdentifiers(t *testing.T) {
	body := `{"lessons":[{
		"evtId":999888,"evtDate":"2026-10-26","evtCode":"LSF0","evtHPos":1,"evtDuration":1,
		"classDesc":"5A LICEO SCIENTIFICO","authorName":"VERDI PAOLO",
		"subjectId":210068,"subjectCode":"MAT","subjectDesc":"MATEMATICA",
		"lessonType":"Lezione",
		"lessonArg":"Ripasso per S12345678A (matricola 12345678), CF RSSMRA11A01H501X, contatto mario.rossi@example.com"
	}]}`
	result, err := newPrivacyTestClient(body).GetLessons(context.Background(), nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	serialized := assertRedacted(t, result,
		"VERDI", "PAOLO", "5A LICEO", "999888", "210068",
		"S12345678A", "12345678", "RSSMRA11A01H501X", "example.com",
	)
	assertKept(t, serialized, "MATEMATICA", "2026-10-26", "LSF0", redactedMarker)
}

func TestAgendaRedactsTeacherAndClass(t *testing.T) {
	body := `{"agenda":[{
		"evtId":630205,"evtCode":"AGHW","evtDatetimeBegin":"2026-11-19T10:00:00+01:00",
		"evtDatetimeEnd":"2026-11-19T11:00:00+01:00","isFullDay":false,
		"notes":"Pag. 467 n. 210-212","authorName":"NERI ANNA","classDesc":"5A LICEO",
		"subjectDesc":"FISICA","homeworkId":424242
	}]}`
	fromTo := parseAbsenceTestDate(t, "2026-11-19")
	result, err := newPrivacyTestClient(body).GetAgenda(context.Background(), fromTo, fromTo)
	if err != nil {
		t.Fatal(err)
	}
	serialized := assertRedacted(t, result, "NERI", "ANNA", "5A LICEO", "630205", "424242")
	assertKept(t, serialized, "FISICA", "2026-11-19", "Pag. 467 n. 210-212")
}

func TestHomeworksRedactTeacherAndPrivateMessages(t *testing.T) {
	body := `{"items":[{
		"evtId":125021,"evtCode":"NEWDC","teacherId":7654321,"teacherName":"GIALLI MARCO",
		"homeworkDesc":"Esercizi pag. 12 nn. 1-5","homeworkDone":false,"homeworkMarkedDone":false,
		"assignmentDate":"2026-09-10","expiryDate":"2026-09-14",
		"subjectId":210064,"subjectDesc":"LINGUA E LETTERATURA ITALIANA",
		"lastStudentMsg":"messaggio privato dello studente",
		"lastTeacherMsg":"nota privata del docente",
		"studentFiles":["pagella-personale.pdf"],"teacherFiles":[],"teacherLinks":["https://example.invalid/x"]
	}]}`
	result, err := newPrivacyTestClient(body).ListHomeworks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	serialized := assertRedacted(t, result,
		"GIALLI", "MARCO", "7654321", "125021", "210064",
		"messaggio privato", "nota privata", "pagella-personale.pdf", "example.invalid",
	)
	assertKept(t, serialized, "Esercizi pag. 12", "2026-09-14", "ITALIANA")
}

func TestAbsencesRedactJustificationReasons(t *testing.T) {
	body := `{"events":[{
		"evtId":543814,"evtCode":"ABA0","evtDate":"2026-09-22","evtHPos":null,
		"isJustified":true,"justifReasonCode":"AC","justifReasonDesc":"Motivi di salute con certificato medico",
		"webJustifStatus":1
	}]}`
	result, err := newPrivacyTestClient(body).GetAbsences(context.Background(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	serialized := assertRedacted(t, result, "salute", "certificato medico", "justifReason", "543814")
	assertKept(t, serialized, "ABA0", "2026-09-22", "isJustified")
}

func TestNoticeboardRedactsSenderAndAttachmentFileNames(t *testing.T) {
	body := `{"items":[{
		"pubId":40000001,"pubDT":"2026-10-21T16:01:14+02:00","readStatus":false,
		"evtCode":"CF","cntTitle":"CIRC. N. 110 - Sciopero generale","cntCategory":"Circolare",
		"cntHasAttach":true,"senderName":"SEGRETERIA PERSONA",
		"attachments":[{"fileName":"scheda-personale-studente.pdf","attachNum":1}]
	}]}`
	result, err := newPrivacyTestClient(body).GetNoticeboard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	serialized := assertRedacted(t, result, "SEGRETERIA PERSONA", "scheda-personale")
	assertKept(t, serialized, "CIRC. N. 110", "40000001", `"attachNum":1`)
}

func TestDidacticsRedactTeacherIdentity(t *testing.T) {
	body := `{"didacticts":[{
		"teacherId":"A7654321","teacherName":"ROSSI LUCA","teacherFirstName":"LUCA","teacherLastName":"ROSSI",
		"folders":[{
			"folderId":10218873,"folderName":"Matematica","lastShareDT":"2025-11-21T09:46:29+01:00",
			"contents":[{"contentId":10218874,"contentName":"Scheda esercizi","objectId":5844429,"objectType":"file","shareDT":"2025-11-21T09:46:29+01:00"}]
		}]
	}]}`
	result, err := newPrivacyTestClient(body).GetDidactics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	serialized := assertRedacted(t, result, "ROSSI", "LUCA", "A7654321", "folderId", "objectId", "10218873", "5844429")
	assertKept(t, serialized, "Matematica", "Scheda esercizi", "10218874", `"objectType":"file"`)
}

func TestUnknownFutureFieldsFailClosed(t *testing.T) {
	// Fields the project has never seen, a nested card object, and a new
	// top-level correlation field must all be dropped, not forwarded.
	body := `{"correlationId":"corr-12345678","lessons":[{
		"evtDate":"2026-10-26","subjectDesc":"STORIA","lessonArg":"Cap. 4",
		"futurePersonalField":"valore-personale-mai-visto",
		"studentPhoto":"base64-fotocamera-personale",
		"card":{"firstName":"MARIO","lastName":"ROSSI","fiscalCode":"RSSMRA11A01H501X","birthDate":"2011-01-01"}
	}]}`
	result, err := newPrivacyTestClient(body).GetLessons(context.Background(), nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	serialized := assertRedacted(t, result,
		"corr-12345678", "valore-personale-mai-visto",
		"base64-fotocamera-personale", "MARIO", "RSSMRA11A01H501X", "2011-01-01",
	)
	assertKept(t, serialized, "STORIA", "Cap. 4")
}

func TestCredentialsErrorsDoNotContainPath(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nonexistent", "credentials.txt")
	if _, err := NewFromFile(missing); err == nil {
		t.Fatal("expected error for missing credentials file")
	} else if strings.Contains(err.Error(), missing) {
		t.Fatalf("error leaks credentials path: %v", err)
	}

	if runtime.GOOS == "windows" {
		t.Skip("permission-bit check is POSIX-only")
	}
	broad := filepath.Join(t.TempDir(), "credentials.txt")
	if err := os.WriteFile(broad, []byte("S12345678A\ntest-only-password\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewFromFile(broad); err == nil {
		t.Fatal("expected error for overly broad credentials permissions")
	} else if strings.Contains(err.Error(), broad) {
		t.Fatalf("error leaks credentials path: %v", err)
	}
}

func TestTransportErrorDoesNotLeakStudentID(t *testing.T) {
	client := &Client{
		uid:      "S12345678A",
		password: "test-only-password",
		student:  "12345678",
		http: &http.Client{Transport: absenceTestTransport(func(req *http.Request) (*http.Response, error) {
			if strings.HasSuffix(req.URL.Path, "/auth/login") {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"token":"test-token"}`)),
					Request:    req,
				}, nil
			}
			return nil, errors.New("dial failed for " + req.URL.String())
		})},
	}
	_, err := client.GetLessons(context.Background(), nil, nil, nil)
	if err == nil {
		t.Fatal("expected transport error")
	}
	if strings.Contains(err.Error(), "12345678") || strings.Contains(err.Error(), "students/") {
		t.Fatalf("error leaks student identifier or URL: %v", err)
	}
}

func TestDownloadsStillReturnRawBytesLocally(t *testing.T) {
	// The privacy filter applies to MCP tool results. Downloaded files
	// are written to the local destination chosen by the user and their
	// bytes are never embedded in a tool result, so they must stay intact.
	client := newAbsenceTestClient(func(*http.Request) {})
	mimeType, body, err := client.GetDidacticsItem(context.Background(), "material-123")
	if err != nil {
		t.Fatal(err)
	}
	if mimeType != "application/json" || string(body) != `{"absences":[]}` {
		t.Fatalf("download changed: %s %q", mimeType, body)
	}
}
