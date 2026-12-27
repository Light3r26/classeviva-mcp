---
name: classeviva-setup
description: Usa il plugin ClasseViva per richieste naturali su compiti, lezioni, assenze, agenda, bacheca, allegati e materiali didattici, anche se l'utente non nomina ClasseViva o la skill; guida la prima configurazione delle credenziali e instrada le richieste di aggiornamento del plugin alla procedura locale del repository. Gli strumenti restituiscono solo dati scolastici filtrati lato server: nessun dato anagrafico dello studente è disponibile all'agente, con qualsiasi agente MCP (Codex, Claude Code, Cursor, OpenCode, VS Code o altri).
---

# ClasseViva

Usa gli strumenti MCP ClasseViva per leggere i dati scolastici dell'account configurato localmente. Il server MCP è un processo locale standard (stdio) registrato nella configurazione MCP dell'agente in uso con il nome `classeviva`; è indipendente dall'agente (Codex, Claude Code, Cursor, OpenCode, VS Code o altro client MCP locale). Attiva questa skill anche per richieste come «che compiti ho domani?», «quali lezioni ho domani?», «quanti giorni di assenza ho?» o «ci sono nuovi avvisi?», senza chiedere all'utente di nominare il plugin o la skill.

Se gli strumenti MCP ClasseViva non sono disponibili nella conversazione corrente, non fingere di aver consultato ClasseViva e non sostituire i dati con supposizioni. Verifica nella configurazione MCP del tuo agente che esista un server `classeviva` il cui comando punti a un binario `bin/classeviva` esistente del checkout corrente (con percorso assoluto per l'ambito utente, oppure relativo alla radice del workspace per le config di progetto incluse nel repository). Se manca o punta a un binario vecchio: compila con `make build` dalla radice del checkout, registra il server secondo le istruzioni dell'agente in uso (vedi «Compatibilità con gli agenti» nel README; per Codex `make install-local-plugin`, per Claude Code `make install-claude`), poi apri una nuova conversazione: gli strumenti di una sessione già aperta non si aggiornano.

## Installazione e aggiornamento del server

Il contratto richiesto a qualsiasi agente è minimale: un server MCP locale con comando uguale al percorso del binario `classeviva` (assoluto, oppure relativo alla radice del workspace per le config di progetto) e nessun argomento. Il repository include già le registrazioni di progetto per Claude Code (`.mcp.json`), Cursor (`.cursor/mcp.json`), VS Code (`.vscode/mcp.json`) e OpenCode (`opencode.json`), oltre al manifest plugin per Claude Code (`.claude-plugin/plugin.json`) e all'installazione dedicata per Codex. Per un agente non elencato usa il comando di registrazione MCP della sua documentazione. Le credenziali sono locali all'host e alla home dell'utente: la stessa configurazione nel file utente degli agenti li condivide, senza doverle reinserire per ogni agente.

Se l'utente chiede di aggiornare il repository, il plugin o il server alla versione più recente: aggiorna il checkout (`git pull --ff-only`, senza cancellare modifiche locali o dati utente), ricompila con `make build` e riallinea la registrazione del tuo agente. Se sei in Codex e il checkout è quello del marketplace locale, puoi seguire anche `.agents/skills/update-classeviva-mcp/SKILL.md` in quel checkout; quella procedura è specifica per l'installazione Codex e non si applica agli altri agenti.

Se il server non compare nella configurazione MCP del tuo agente, oppure l'agente segnala che il binario è mancante o incompatibile, verifica sistema operativo e architettura (il binario tracciato è Linux amd64; altrove serve `make build`), quindi controlla che siano disponibili `make` e Go 1.25 o successivo (`go version`). Se Go manca, consulta [le istruzioni ufficiali di installazione di Go](https://go.dev/doc/install); se manca `make`, installa GNU Make usando il gestore di pacchetti o gli strumenti ufficiali del sistema. Non installare Go da siti di terze parti.

## Primo utilizzo e credenziali

Prima di leggere qualsiasi dato, chiama `get_setup_status`.

- Se `configured` è `true`, continua con la richiesta dell'utente.
- Se `configured` è `false`, oppure una chiamata segnala credenziali mancanti o non valide, avvia la configurazione:
  1. Chiama `begin_credentials_setup`.
  2. Apri subito l'URL restituito nel browser locale: se il tuo agente ha uno strumento per aprire URL nel browser integrato usalo; altrimenti mostra il link all'utente e chiedi di aprirlo nel suo browser locale.
  3. Spiega che l'utente deve inserire UID e password nella pagina locale e premere **Salva credenziali**. Non chiedere mai quei valori nella chat, nei parametri MCP o in un file del progetto.
  4. Attendi che l'utente confermi il completamento. Poi richiama `get_setup_status`; procedi con i dati solo se `configured` è `true`.
- Se il link è scaduto, la pagina è stata chiusa o l'utente segnala un errore del link, avvia una nuova sessione con `begin_credentials_setup` e usa il nuovo URL.

Il server della configurazione ascolta solo su `127.0.0.1`; il link è casuale, monouso e scade dopo 10 minuti. Le credenziali vengono salvate localmente dal programma. Non leggere, trascrivere o riportare UID e password; `get_setup_status` restituisce soltanto il booleano `configured` (mai il percorso del file, che contiene il nome utente del sistema operativo).

## Strumenti

- `get_setup_status`: verifica se esiste una configurazione utilizzabile. Restituisce solo `configured` (booleano).
- `begin_credentials_setup`: crea il link temporaneo per configurare UID e password nel browser locale.
- Non esiste uno strumento per il profilo dello studente: è stato rimosso di proposito (0.2.0), perché la scheda contiene nome, data di nascita e codice fiscale. Se l'utente chiede «chi sono» o dati anagrafici, spiega che l'agente non può vederli e che i dati restano su ClasseViva.
- `list_homeworks`: legge la sezione Compiti separata dall’agenda; restituisce tutte le consegne disponibili, con `assignmentDate` e `expiryDate`, senza segnare nulla come fatto.
- `get_agenda`: legge eventi e annotazioni dell’agenda. Richiede `from` e `to` come date ISO `YYYY-MM-DD`, estremi inclusi. Per un solo giorno usa la stessa data in entrambi i campi.
- `list_lessons`: elenca le lezioni di oggi se non riceve date, di un singolo giorno con `date`, oppure di un intervallo inclusivo con `from` e `to` in formato ISO `YYYY-MM-DD`. Usalo per richieste specifiche sull'orario o sulle lezioni; usa `get_agenda` per la vista combinata di compiti ed eventi.
- `list_absences`: elenca gli eventi di assenza (tipo, data, stato di giustificazione). Senza date restituisce tutti gli eventi; `from` da solo restituisce i dati a partire da quella data; `from` e `to` insieme delimitano un intervallo inclusivo. Per un giorno usa la stessa data in entrambi i campi. I motivi di giustificazione non sono mai esposti.
- `list_noticeboard`: elenca gli avvisi senza marcarli come letti.
- `mark_notice_read`: segna un singolo avviso come letto su ClasseViva, modificando lo stato remoto. Richiede `event_code` e `publication_id` dai metadati e consenso esplicito dell’utente prima della chiamata; non scarica allegati.
- `get_notice_attachment`: scarica l'allegato nel percorso assoluto completo `destination_path`. Richiede `event_code`, `publication_id` e `destination_path`; `attach_num` proviene da `attachments[].attachNum` e predefinito a `1`. Restituisce percorso, MIME type e dimensione; non sovrascrive file e non segna l'avviso come letto.
- `list_didactics`: elenca i materiali didattici.
- `download_didactics_item`: scarica e salva il materiale didattico nel percorso assoluto completo `destination_path`. Richiede `content_id` e `destination_path`; restituisce percorso, MIME type e dimensione, e non sovrascrive file esistenti.

`list_didactics` recupera solo i metadati e non scarica gli allegati. Per sapere quali materiali esistono, i loro nomi o altre informazioni già presenti nell’elenco, usa solo `list_didactics`. Per scaricare, leggere o analizzare un documento, usa `download_didactics_item` indicando un percorso assoluto completo, poi apri il file locale restituito. Se l’utente non indica dove salvarlo, chiedi il percorso prima della chiamata. Il tool non sovrascrive file esistenti.

Quando l’utente chiede compiti o consegne, consulta sempre sia `list_homeworks` sia `get_agenda`: le consegne possono comparire in una sola delle due fonti. Filtra i compiti per `expiryDate` (scadenza), non per `assignmentDate`; valuta le annotazioni dell’agenda e segnala eventuali duplicati senza ripeterli. Se una fonte fallisce o manca una data, dichiaralo e non concludere che non ci siano compiti.

Per «domani», «oggi» o un giorno della settimana, determina prima la data di calendario nel fuso orario dell'utente, se noto, e passala a `list_lessons` quando la richiesta riguarda le lezioni, a `list_absences` quando riguarda le assenze, oppure a `get_agenda` quando riguarda compiti o eventi. Usa il formato `YYYY-MM-DD`. Se il fuso orario può cambiare il giorno e non è noto, chiedilo.

## Limiti

Tutti gli strumenti MCP restituiscono output già filtrato lato server con allowlist: l'agente non può vedere nome, UID, matricola, codice fiscale, data di nascita, classe, scuola, nomi dei docenti, motivi di giustificazione delle assenze né messaggi privati. Non chiedere all'utente questi dati per «completare» una risposta e non dichiararli ricavati da ClasseViva. Le stringhe libere conservate (testo dei compiti, argomenti delle lezioni, titoli degli avvisi) sono ripulite da UID, matricola, codice fiscale ed e-mail, ma un nome scritto in prosa da un docente può restare: trattale come contenuto potenzialmente personale. I file scaricati con i tool di download stanno su disco e non passano dal filtro: aprili solo se l'utente chiede esplicitamente di leggerne il contenuto.

Gli strumenti di consultazione MCP non modificano dati ClasseViva; `mark_notice_read` segna un avviso come letto solo dopo consenso esplicito e gli strumenti non caricano file; i due tool di download salvano invece il file sul disco locale nel percorso assoluto indicato. Nota sugli allegati: in una verifica API diretta, il download di un avviso non letto ha restituito `152:CvvRestApi/access to content not allowed`; lo stesso download è riuscito dopo la marcatura di lettura. Per quel caso la marcatura era necessaria, ma non è confermata come regola universale. Il client MCP nasconde il corpo delle risposte HTTP non riuscite, quindi l'agente vedrà un errore di stato, per esempio HTTP 404, e non il codice `152`; un 404 può avere anche altre cause. Se gli identificativi copiati dai metadati sono corretti e il download fallisce, spiega che lo stato non letto è una possibile causa, senza presentarla come certa. Chiedi consenso esplicito prima di qualsiasi marcatura. Dopo consenso esplicito usa il tool separato `mark_notice_read`, con gli identificativi dell’avviso; non segnare automaticamente e non dichiarare che il tool di download lo abbia fatto. Presenta percorso, MIME type e dimensione e apri il file locale restituito se l'utente chiede di leggere o analizzare il contenuto. Presenta i risultati con date e materie quando disponibili.
