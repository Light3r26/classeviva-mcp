# ClasseViva

Repository locale con un server MCP scritto in Go e la skill **ClasseViva**, utilizzabili con qualsiasi agente che supporti server MCP locali (stdio) e skill: Codex, Claude Code, Cursor, OpenCode, VS Code. La skill guida l'agente nell'uso naturale degli strumenti e nella configurazione iniziale. Dopo l'installazione locale puoi chiedere: «Che compiti ho domani?» senza menzionare né il plugin né la skill. Il server richiede un agente in esecuzione sullo stesso host (locale o desktop locale); le varianti cloud/remota degli agenti non possono avviare un processo stdio locale.

## Compatibilità con gli agenti

Il server è un normale server MCP stdio: non dipende da alcun agente specifico. Per registrarlo usa la configurazione del tuo agente; il repository include già i file pronti per l'ambito progetto (percorso relativo al checkout, quindi avvia l'agente nella radice del repository):

| Agente | Configurazione inclusa | Registrazione globale (qualsiasi cartella) |
| --- | --- | --- |
| Claude Code | `.mcp.json` + manifest `.claude-plugin/plugin.json` (installabile come plugin) | `make install-claude` (scope utente, percorso assoluto) |
| Cursor | `.cursor/mcp.json` | copia la voce in `~/.cursor/mcp.json` con percorso assoluto |
| OpenCode | `opencode.json` | aggiungi la voce `mcp.classeviva` al config utente di OpenCode con percorso assoluto |
| VS Code | `.vscode/mcp.json` | — (scope workspace) |
| Codex | installazione dedicata (vedi sotto) | `make install-local-plugin` |

Per un agente non elencato, registra un server MCP locale con comando `<percorso-assoluto>/bin/classeviva` e nessun argomento; è l'unico contratto richiesto. Prima della registrazione compila il binario (`make build`, richiede Go 1.25+ e `make`) oppure usa il binario Linux amd64 già incluso in `bin/classeviva`: su macOS/Windows serve una build locale. La skill in `skills/classeviva-setup/` è nel formato Agent Skills: copiala nella directory delle skill del tuo agente se non la carica dal checkout. Dopo la registrazione apri una nuova sessione: gli strumenti di una sessione già aperta non si ricaricano automaticamente.

## Installazione locale in Codex

Il plugin usa un server MCP locale. Per renderlo disponibile in tutte le conversazioni locali, clona il repository ed esegui:

```sh
git clone https://github.com/Maro314o/classeviva-mcp
cd classeviva-mcp
make install-local-plugin
```

Il comando (solo Codex) compila il server, installa la skill dal marketplace di questo checkout e registra il server MCP con percorso assoluto nel config locale di Codex. In questo modo le nuove conversazioni locali sullo stesso host possono usare `list_lessons` e `list_absences` anche se lavorano in un'altra cartella. Ogni altro utente o host deve eseguire la stessa installazione nel proprio ambiente. Dopo l'installazione, apri una nuova conversazione per caricare gli strumenti.

### Istruzioni per l'agente che esegue l'installazione

Quando l'utente chiede di installare ClasseViva seguendo questo README:

1. Clona il repository `Maro314o/classeviva-mcp` nell'ambiente locale dell'utente.
2. Registra il server secondo l'agente in uso: per Codex esegui `make install-local-plugin` e controlla `codex plugin list` e `codex mcp list`; per gli altri agenti usa la tabella in «Compatibilità con gli agenti» (config incluse nel checkout oppure `make install-claude` per Claude Code).
3. Apri una nuova conversazione locale per caricare gli strumenti.
4. Prima di leggere dati, chiama `get_setup_status`. Se `configured` è `false`, segui la procedura della skill: chiama `begin_credentials_setup`, apri il link nel browser locale (o mostralo all'utente se non hai uno strumento per aprire URL) e lascia che inserisca le credenziali lì. Attendi la sua conferma e verifica di nuovo lo stato.
5. Non chiedere, leggere o copiare le credenziali nella chat o nel repository.

Testo che l'utente può dare al proprio agente:

> Installa il plugin ClasseViva seguendo il README di questo repository. Poi verifica che gli strumenti siano disponibili e, se le credenziali non sono configurate, avvia la procedura nel browser locale. Non chiedermi di scrivere le credenziali in chat.

### Aggiornare un'installazione Codex esistente

Sul computer in cui il plugin Codex è già installato, individua il checkout usato da Codex con `codex plugin marketplace list` e apri quella cartella. Controlla che il checkout sia pulito, poi aggiorna e reinstalla:

```sh
git status --short --branch
git pull --ff-only origin main
make install-local-plugin
```

Infine apri una nuova conversazione locale: quelle già aperte non ricaricano i tool. Il pull aggiorna il clone e `make install-local-plugin` ricompila il server per quel computer e aggiorna plugin e registrazione MCP. Le credenziali restano nella configurazione utente locale e non vengono trasferite o sovrascritte. Non usare reset o pulizie Git per superare modifiche locali. Per la procedura completa, inclusi controlli e casi di conflitto, vedi [la skill locale di aggiornamento](.agents/skills/update-classeviva-mcp/SKILL.md).

### Requisiti e piattaforme

Il repository distribuisce un eseguibile già compilato per **Linux amd64**. Per ricompilare il server su un altro sistema operativo o dopo modifiche usa `make build`; la compilazione richiede Go 1.25 o successivo e `make`.

Se Go non è installato, scegli il sistema operativo e segui la [procedura ufficiale di installazione di Go](https://go.dev/doc/install); poi apri un nuovo terminale e verifica `go version`. Se manca `make`, installa GNU Make usando il gestore di pacchetti o gli strumenti di sviluppo ufficiali del sistema.

## Primo avvio e credenziali

Al primo utilizzo, l'agente controlla lo stato con `get_setup_status`. Se `configured` è `false`, avvia `begin_credentials_setup` e apre (o mostra all'utente) una pagina temporanea nel browser locale. Inserisci UID e password ClasseViva nella pagina e premi **Salva credenziali**; poi torna alla conversazione e conferma il completamento.

La pagina comunica soltanto con il programma locale su `127.0.0.1`, usa un link casuale e temporaneo e scade dopo 10 minuti. Le credenziali non passano dalla chat. Il percorso esatto del file di configurazione dipende dal sistema e si può ottenere con:

```sh
bin/classeviva --credentials-path
```

Il file contiene l'UID alla prima riga e la password alla seconda. È possibile specificare un percorso diverso con `CLASSEVIVA_CREDENTIALS_FILE`. Su macOS e Linux il programma imposta permessi privati sulla cartella e sul file.

Le credenziali non fanno parte del plugin. Non salvarle nel repository, in `plugin.json`, nei file MCP o nella conversazione. Il file `credentials.txt` è escluso da Git.

## Strumenti MCP

Per l'inventario delle rotte ClasseViva effettivamente usate, delle chiamate
diagnostiche e delle API non implementate, consulta
[`docs/classeviva-api.md`](docs/classeviva-api.md).

| Strumento | Uso |
| --- | --- |
| `get_setup_status` | Controlla se le credenziali locali sono configurate; restituisce solo il booleano `configured`, mai UID, password o percorso del file. |
| `begin_credentials_setup` | Avvia la pagina temporanea per inserire le credenziali. |
| `get_agenda` | Legge eventi e annotazioni dell’agenda per un intervallo di date ISO `YYYY-MM-DD`, inclusivo. Per un giorno usa la stessa data in `from` e `to`. |
| `list_homeworks` | Legge tutte le consegne della sezione Compiti, comprese date di assegnazione e scadenza, senza modificarle. Per cercare compiti consulta anche `get_agenda`. |
| `list_lessons` | Elenca le lezioni di oggi, di un giorno (`date`) o di un intervallo (`from` e `to`), in formato ISO `YYYY-MM-DD`. |
| `list_absences` | Elenca le assenze complete, da una data (`from`) o in un intervallo (`from` e `to`), in formato ISO `YYYY-MM-DD`. |
| `list_noticeboard` | Elenca gli avvisi senza marcarli come letti. |
| `mark_notice_read` | Segna un avviso come letto su ClasseViva, modificandone lo stato; richiede consenso esplicito e usa `event_code` e `publication_id`. |
| `get_notice_attachment` | Salva l'allegato nel `destination_path` assoluto indicato e restituisce percorso, MIME type e dimensione. Non sovrascrive file esistenti e non segna l'avviso come letto. Usa `event_code`, `publication_id` e `attach_num` (`attachments[].attachNum`; predefinito `1`). |
| `list_didactics` | Elenca i materiali didattici. |
| `download_didactics_item` | Salva il materiale didattico in `destination_path`, un percorso assoluto completo di nome file. Restituisce percorso, MIME type e dimensione; non sovrascrive file esistenti. |

## Privacy: che cosa vede l'agente

Il server MCP gira in locale, ma i risultati dei suoi strumenti entrano nel contesto dell'agente e possono raggiungere il provider del modello. Per questo **nessun payload ClasseViva arriva grezzo all'agente**: il client applica una proiezione con allowlist per singolo endpoint (`internal/classeviva/privacy.go`) prima di restituire qualsiasi JSON. È un filtro *fail-closed*: un campo viene inoltrato solo se è elencato esplicitamente per quell'endpoint; i campi nuovi o sconosciuti che l'API potrà aggiungere in futuro vengono scartati per impostazione predefinita, non inoltrati.

Non raggiungono mai l'agente:

- i dati anagrafici dello studente: nome, cognome, UID, matricola numerica, codice fiscale, data di nascita, foto, contatti, nomi dei genitori. Il tool `get_profile` è stato **rimosso** in 0.2.0 (la scheda `/card` contiene proprio questi dati e nessun compito dell'agente li richiede); `get_setup_status` restituisce solo il booleano `configured`, perché il percorso del file credenziali contiene il nome utente del sistema operativo (resta ottenibile in terminale dall'operatore umano con `bin/classeviva --credentials-path`, mai via MCP);
- gli identificativi «deboli» che, combinati con date e materie, restringono l'identità: descrizione della classe, codici scuola/classe, ID interni degli eventi (`evtId`, `subjectId`, …);
- i nomi e gli ID dei docenti (`authorName`, `teacherName`, `teacherId`, …), i motivi di giustificazione delle assenze (possono essere dati sanitari), i messaggi privati studente↔docente nella sezione Compiti, i nomi dei file degli allegati della bacheca (viene esposto solo `attachNum`, sufficiente per scaricare);
- credenziali e token: non compaiono nei risultati né nei messaggi di errore, che non includono più percorso del file credenziali né URL delle richieste (contengono la matricola).

Restano visibili all'agente solo i campi operativi necessari alle risposte: date, materie, codici evento, testi di compiti/argomenti/titoli e gli ID funzionali ai download (`pubId`, `contentId`, `attachNum`). Nelle stringhe libere conservate, UID, matricola, password, codice fiscale ed e-mail vengono sostituiti con `[omesso]`. **Rischio residuo dichiarato:** un nome scritto in prosa dentro un testo libero (per esempio una nota del docente) non è rilevabile automaticamente; se un compito richiede anonimato assoluto, i testi liberi vanno trattati come contenuti personali. I file scaricati dai tool di download sono scritti su disco nel percorso scelto e non sono incorporati nel risultato MCP; se poi l'agente li apre su richiesta esplicita, il contenuto entra nel contesto e può contenere nomi: aprirli solo quando serve davvero.

Le chiamate di consultazione non modificano dati ClasseViva; `mark_notice_read` segna un avviso come letto dopo consenso esplicito. I due tool di download scrivono sul disco locale nel percorso esplicitamente fornito. Nota: in una verifica API diretta un allegato di un avviso non letto è stato rifiutato con `152:CvvRestApi/access to content not allowed`; dopo la marcatura di lettura lo stesso download è riuscito. Per quel caso la marcatura era necessaria, ma non è una regola universale confermata. Il client MCP nasconde il body degli errori HTTP: l'agente riceve un errore come HTTP 404, non il codice `152`, e un 404 può avere altre cause. Se gli ID verificati nella bacheca sono corretti e il download fallisce, lo stato non letto è una possibile causa, non una certezza. Spiega l'effetto e chiedi consenso prima di qualsiasi marcatura. Il tool separato `mark_notice_read` segna un avviso come letto solo dopo consenso esplicito; nessuno dei download lo fa automaticamente. `list_didactics` restituisce solo i metadati filtrati (cartelle, nomi dei contenuti, `contentId`); usalo per sapere quali materiali esistono e come si chiamano. Per scaricare un allegato o un materiale didattico, indica un percorso assoluto completo di nome file. I tool non sovrascrivono file esistenti; dopo il download l'agente può aprire il percorso restituito per leggere o analizzare il contenuto, tenendo presente che il contenuto del file non passa dal filtro privacy dell'MCP (vedi sezione precedente).

## Se il server MCP non si avvia

Controlla la registrazione nel tuo agente (per Codex: `codex mcp list` e `codex plugin list`; verifica che il comando punti a un binario esistente del checkout corrente). Se il server non è registrato, oppure punta a un binario vecchio, ricompila ed esegui la registrazione del tuo agente (per Codex: `make install-local-plugin`; per Claude Code: `make install-claude` oppure la config `.mcp.json` inclusa). Poi apri una nuova conversazione locale. Se il server continua a non partire, riporta l'errore preciso invece di dichiarare disponibili gli strumenti.

## Troubleshooting

- **Gli strumenti non sono disponibili:** controlla la configurazione MCP del tuo agente; dal checkout esegui `make build` e la registrazione del tuo agente, poi apri una nuova conversazione locale.
- **Il link di configurazione è scaduto o non valido:** chiedi all'agente di avviare una nuova configurazione e apri l'ultimo link che ti mostra. Il link precedente non è riutilizzabile.
- **Le credenziali risultano mancanti:** controlla soltanto il valore booleano di `get_setup_status` e ripeti la configurazione dal browser. Non stampare né aprire il file delle credenziali.

## Build per chi mantiene il plugin

Per compilare il binario per il sistema e l'architettura correnti:

```sh
make build
```

Dopo modifiche al codice, ricompila e riallinea la registrazione del tuo agente:

```sh
make build
make install-local-plugin   # solo Codex: marketplace locale + registrazione MCP
make install-claude         # solo Claude Code: registrazione utente con percorso assoluto
```

Per gli altri agenti basta `make build`: i file di configurazione inclusi (`.mcp.json`, `.cursor/mcp.json`, `.vscode/mcp.json`, `opencode.json`) puntano a `bin/classeviva` del checkout. Dopo l'installazione apri una nuova conversazione, perché gli strumenti disponibili nella conversazione corrente non vengono ricaricati automaticamente.

Il binario Linux amd64 `bin/classeviva` è incluso nel repository per rendere installabile il plugin su Linux senza toolchain Go. Su altri sistemi, `make build` compila un eseguibile nativo a partire dal sorgente; serve Go 1.25 o successivo e `make`.

Per i dettagli sui formati di plugin dei singoli agenti, consulta la documentazione ufficiale di ciascun prodotto (Codex, Claude Code, Cursor, OpenCode, VS Code).
