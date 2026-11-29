# WAV, Bandcamp e controlli della raccolta

## Obiettivo

Completare il normale flusso di tagging dei WAV e rendere più semplice scegliere una proposta e configurare la tabella, anche dal telefono. Gestire la scansione automatica in modo discreto. Questa specifica descrive il lavoro proposto.

## Approcci e decisioni

- **Filtro dei match.** Tra menu compatto e pulsanti visibili, l'utente ha scelto pulsanti con icone, nomi e selezione multipla. Le fonti selezionate si combinano e lasciano intatto l'ordine dei candidati. **All sources** azzera il filtro. Il filtro agisce sui risultati disponibili senza inviare altre richieste.
- **Colonne.** Il pannello con le frecce richiede di uscire dalla tabella. L'utente preferisce il trascinamento diretto. La proposta usa una maniglia nell'intestazione e indica il punto di inserimento. La maniglia funziona con mouse e touch, mentre il resto della tabella conserva lo scorrimento. Il nome continua a ordinare e il bordo continua a ridimensionare. Il pannello rimane disponibile come alternativa accessibile, con l'etichetta proposta **Reorder columns**. Si chiude al clic o tocco esterno e lascia che il controllo toccato esegua la propria azione. **Escape** e **Close** riportano il focus al pulsante di apertura. Selezione e azioni restano ai bordi della tabella e l'ordine si salva separatamente per raccolta.
- **Bandcamp.** L'utente ha scelto la ricerca nel browser e l'incolla del link. **Search on Bandcamp** apre la ricerca per artista e titolo. **Paste track or release link** accetta un link a una traccia o a un album e propone i risultati per la revisione. L'API ufficiale è dedicata agli account e alle vendite, mentre il lookup URL di MusicBrainz trova solo i link censiti. Verificare per prima la lettura dei metadati pubblici delle pagine Bandcamp e la copertura di tracce e album. Con URL non supportati, dati incompleti o pagina irraggiungibile il campo mostra un esito esplicito. L'origine mostrata corrisponde alla fonte dei metadati. Se la lettura diretta risulta impraticabile, documentare il limite prima di decidere se adottare la copertura parziale via MusicBrainz. La ricerca multi-provider automatica resta fuori dallo scopo di questo flusso. [API Bandcamp](https://bandcamp.com/developer) · [Lookup URL MusicBrainz](https://musicbrainz.org/doc/MusicBrainz_API#url-by-text)
- **WAV.** L'utente richiede che i WAV siano modificabili. La proposta salva tag e copertina come ID3v2 incorporato in RIFF/WAVE, seguendo l'approccio di Picard. RIFF INFO da solo non copre i metadati richiesti. Preservare tutti i blocchi estranei al tagging, inclusi i RIFF INFO esistenti, e gli stessi byte audio. Quando Willem scrive ID3v2, quel blocco determina i metadati mostrati dopo la scrittura, anche per i campi cancellati. Usare il normale flusso di bozza, revisione, scrittura, spostamento e Undo. Rendere espliciti nel blocco di revisione i contenitori o file non rappresentabili in sicurezza. La compatibilità con programmi esterni dipende dal loro supporto a ID3v2 nei WAV. [Compatibilità WAV di Picard](https://picard-docs.musicbrainz.org/en/v3.0/config/options_tags_compatibility_wave.html)

## Scansione e tabella

- Evitare il toast e la voce non letta per il successo della scansione automatica all'avvio, anche se si conclude mentre l'utente ha aperto la raccolta. Mantenere visibili gli errori e gli esiti delle scansioni manuali, comprese quelle riprese dopo un riavvio. Conservare le notifiche storiche.
- Rendere leggibile **Scan folders** su Inbox e Music library in light e dark, compresi hover, focus e stato occupato. Riprodurre il problema sulla vista autenticata prima di modificare lo stile.
- Togliere **Scroll sideways for more columns.** dalla tabella e mantenere l'accesso alle colonne tramite scorrimento.
- Per **MusicBrainz: unavailable**, i log riportano HTTP 503. Il codice può indicare limitazione per IP o sovraccarico. La correzione delle richieste a MusicBrainz richiede una causa riproducibile.

## Verifiche

- L'anteprima con i pulsanti è stata verificata a 1440 e 375 px in light e dark. Provate la selezione congiunta di due fonti, la deselezione, la reimpostazione e la conservazione dell'ordine dei risultati.
- Il WAV fornito è un RIFF/WAVE Extensible stereo a 24 bit e 48 kHz, con blocchi JUNK, fmt, LIST e data. Le prove di scrittura si fanno su una copia. Verificare il round-trip di tag e cover, l'hash dell'audio, la preservazione dei blocchi, l'Undo e i controlli sui file danneggiati.
- Verificare sul prodotto il trascinamento, ordinamento, ridimensionamento, persistenza, funzionamento da tastiera e chiusura esterna senza sottrarre il focus al controllo usato. Controllare tutte le viste modificate in light e dark su desktop e telefono. Provare anche un risultato Bandcamp, un link irraggiungibile, una scansione automatica e una manuale.
- Aggiornare insieme le guide correnti, la matrice audio, la matrice delle fonti, `DESIGN.md`, la sidecar e la scheda Impeccable della superficie per i comportamenti effettivamente consegnati.

## Esito delle verifiche

Le suite Go e frontend e la build Docker sono passate. In Chrome, la vista autenticata ha superato le prove di contrasto, filtro e riordino a 1440 e 375 px in entrambi i temi. I test hanno confermato il supporto a tag, cover e Undo su una copia del WAV segnalato, il lookup Bandcamp su traccia e album pubblici, e la notifica per la scansione manuale con successo automatico silenzioso. Bandcamp usa i metadati strutturati delle pagine pubbliche sui sottodomini dell'artista. I dettagli sono nel [piano di implementazione](../plans/2026-11-29-willem-wav-bandcamp-and-table-controls.md).

## Correzioni dopo il collaudo

**Scan folders** usa il fondo chiaro solo nel tema light. In dark riprende il fondo antracite e lo stato hover precedente. Il lookup Bandcamp usa il campo condiviso **Paste track or release link**, senza il collegamento esterno di ricerca. Il testo «Compare version and duration before choosing.» è stato rimosso. Il riordino avviene direttamente nella tabella. Con la tastiera, il nome della colonna si sposta con Shift e freccia sinistra o destra. **Downloaded covers** ha 600 pixel come lato massimo predefinito e conserva i valori già salvati. Le guide correnti sono il [README](../../../README.md) e il [sistema di design](../../../DESIGN.md).
