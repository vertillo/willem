# Avvio locale, revisione Inbox, cover e Spotify

## Obiettivo

Avviare l’app completa in locale con Compose, capire dalla tabella se un file è pronto o cosa lo blocca, e applicare alla traccia i tag e la copertina dell’edizione scelta. Il flusso vale anche quando l’utente raggiunge Willem da remoto tramite Tailscale o un dominio configurato con Cloudflare.

## Approcci scelti

| Decisione | Approccio scelto | Alternativa discussa |
| --- | --- | --- |
| Accesso | Compose locale per impostazione predefinita, origine HTTPS esplicita per il proxy remoto. L’accesso agli altri dispositivi passa dall’endpoint remoto. | Pubblicazione HTTP diretta in LAN, che richiederebbe configurare e proteggere un altro tipo di accesso. |
| Rientro in Inbox | Anche Undo richiede una nuova approvazione e recupera la bozza. Il rientro manuale è un nuovo ingresso. | Ripristinare l’approvazione tramite Undo quando la bozza corrisponde esattamente a quella precedente. |
| Cover | Tentare il download quando si sceglie un candidato, inclusi i candidati Spotify. Il fallimento è visibile e recuperabile. | Richiedere un clic per ogni download, con gli stessi controlli sulla provenienza e sul file. |
| Spotify | Fonte alla pari nella ricerca generale. Un link Spotify usa direttamente l’edizione a cui punta. | Dare priorità a Spotify anche per le ricerche generali. |

## Avvio e sessione

Con cartelle e password configurate, `docker compose up -d --build` rende l’app disponibile su `http://127.0.0.1:1846`, usando la porta pubblicata se personalizzata. Compose pubblica solo su loopback. Se configurata, `WILLEM_ORIGIN` specifica l’indirizzo HTTPS esatto visto dal browser tramite l’endpoint remoto. In questa modalità la porta HTTP del backend serve al proxy e il browser usa l’indirizzo HTTPS configurato per il login. L’origine attesa è determinata dalla configurazione, senza derivarla da intestazioni inoltrate. Si conservano il controllo di origine, il token CSRF, la password e il cookie Secure in HTTPS. README ed esempio di configurazione descrivono entrambi i percorsi senza richiedere un’integrazione con il servizio remoto nel codice di Willem.

## Stato della revisione

Lo stato della riga è derivato. L’approvazione resta associata alla versione corrente e alla bozza approvata, secondo il modello esistente. Si applicano queste priorità.

1. **Blocked** se c’è un impedimento che si può individuare. La riga mostra il primo motivo concreto. La preview può mostrare ulteriori motivi.
2. **Needs review** se manca un’approvazione valida per file e bozza correnti.
3. **Ready to move** se l’approvazione è valida e i controlli correnti passano.

Tabella, filtri e preview usano le stesse regole per i controlli che possono eseguire sulla singola traccia, inclusi leggibilità, scrivibilità, campi richiesti dal nome previsto e destinazione già occupata. Se si sceglie un nome diverso nella preview o più tracce dello stesso batch propongono lo stesso percorso, la preview spiega il risultato della selezione. Lo spostamento ricontrolla le precondizioni al momento della scrittura. Se sparisce un impedimento indipendente dal file e dalla bozza, l’approvazione è ancora valida. Una modifica alla bozza o alla versione del file richiede una nuova approvazione. Dopo Undo la bozza recuperata richiede l’approvazione. Una traccia ricomparsa da uno spostamento manuale richiede la revisione sulla base dei tag e della cover presenti al momento della scansione.

## Tag e Spotify

La scelta di un candidato sostituisce l’intero insieme di tag gestiti da Willem. I campi valorizzati dal provider prendono il valore del candidato. I campi gestiti che il provider omette o lascia vuoti vengono rimossi. Le modifiche e le rimozioni esplicite dell’utente hanno sempre precedenza. Cambiando candidato si sostituisce la proposta precedente e si conservano le modifiche manuali. La preview mostra i valori risultanti e i tag che verranno rimossi prima della conferma. I tag proprietari o fuori dall’insieme gestito da Willem e le tracce senza un candidato selezionato mantengono il trattamento corrente. La cover segue le regole della sezione successiva.

Un candidato Spotify entra nello stesso percorso di selezione, bozza, revisione e scrittura degli altri. Un link identifica il risultato Spotify da cui scegliere la traccia o l’edizione. La ricerca generale usa il ranking esistente e la schermata conserva il link alla fonte. Per Spotify si popolano i campi supportati che la risposta rende disponibili, inclusi titolo, artisti, album, artista dell’album, data e numeri di traccia e disco. Il progetto non aggiunge un catalogo alternativo per compensare campi mancanti o indisponibilità dell’API.

## Cover e applicazione

La cover proposta deve corrispondere alla stessa edizione del candidato. Alla selezione si prepara la cover quando il provider la offre, usando il download verificato del server e i limiti già configurabili. Si legano il risultato del download al candidato e alla versione della bozza che l’hanno richiesto. Se l’utente cambia candidato durante il download, una risposta tardiva non può installare la vecchia cover. Scegliere un’altra edizione invalida la cover proposta dal vecchio candidato, preservando le scelte manuali, incluso un upload o una rimozione. I limiti sugli URL, sui redirect e sui dati scaricati restano applicati.

Se l’edizione non offre immagini, la cover originale rimane la scelta predefinita. Se il download fallisce, la bozza mostra il motivo e permette di riprovare o di confermare che si mantiene la cover originale. Una cover proposta e ancora in preparazione, o il cui download è fallito, richiede che si risolva il problema o si scelga di mantenere l’originale prima di dichiarare la traccia pronta. Queste regole di errore e precedenza sono proposte di dettaglio da confermare con il design.

Prima di pubblicare il file, si rilegge la cover frontale del file temporaneo e si verifica che rappresenti la stessa immagine approvata, rispettando come i formati supportati codificano la cover. Per una rimozione esplicita si verifica l’assenza della cover frontale. Un risultato diverso interrompe la pubblicazione e mostra il motivo, preservando il file sorgente. La preview e il risultato si riferiscono alla cover effettivamente approvata, con l’originale disponibile come confronto.

## Verifica prevista

- Avvio Compose in HTTP su loopback, anche con porta personalizzata. Login e scritture dalla modalità locale e da una configurazione HTTPS rappresentativa, con controllo di origine e cookie.
- Approvazione, modifica della bozza, collisione creata e rimossa, rientro manuale e Undo, verificando tabella, filtri e preview.
- Download riuscito, fallito, cambio di edizione con download tardivo e conservazione della scelta manuale. Verifica della cover incorporata in MP3, FLAC e M4A, incluso il caso di scrittura errata prima della pubblicazione.
- Risultato e link Spotify applicabili. Un candidato con campi incompleti rimuove i tag gestiti che mancano, mostra le rimozioni nella preview, rispetta le modifiche manuali e sostituisce i campi del candidato precedente.
