# willem — Selezione, anteprima e navigazione

Stato: approvata per il prototipo. Aggiorna la [specifica Inbox e Music library](2026-11-17-inbox-finalization-design.md) per le interazioni descritte qui.

## Intento e perimetro

La selezione determina la coda di revisione. L’anteprima dell’Inbox riunisce il confronto, l’approvazione e la conferma dello spostamento. La navigazione del browser permette di tornare al lavoro in corso. L’interfaccia resta in inglese e il prototipo simula le operazioni con dati sintetici. Il layout di willem e i temi Argento Light e Argento Dark sono la base visiva. I temi delle piattaforme sono fuori perimetro per scelta dell’utente.

## Approcci per Inbox

- **Approvazione nell’editor.** L’editor mantiene l’approvazione per traccia e la lista quella collettiva. La pagina Review move si apre quando almeno una traccia è pronta. Questo mantiene visibile il prossimo passo nella lista, ma richiede di passare dall’editor all’anteprima per confrontare i cambiamenti prima dello spostamento.
- **Approvazione nell’anteprima, scelto dall’utente.** Review move è disponibile per l’ambito selezionato anche quando tutte le tracce richiedono approvazione. Il confronto, le approvazioni e la conferma sono sulla stessa schermata. Servono stati distinti per le tracce da approvare, quelle pronte e quelle bloccate.

## Selezione e revisione

- Un clic o tocco sulla parte non interattiva di una riga alterna la selezione. Checkbox e relativa etichetta mantengono la stessa azione e il supporto a tastiera. Titolo e pulsante della copertina aprono rispettivamente l’editor e il dialog senza cambiare la selezione.
- **Save & next**, nell’editor singolo dell’Inbox, salva la bozza senza approvarla e apre la prossima traccia selezionata con stato **Needs review**. Come scelta progettuale, la coda segue l’ordine dei risultati al momento dell’apertura dell’editor, con le eventuali selezionate fuori filtro in fondo nell’ordine di selezione. Le nuove selezioni entrano nella coda quando si riapre l’editor. Ogni passaggio esclude le tracce deselezionate, uscite dall’Inbox o senza più bisogno di revisione. La coda parte dalla traccia corrente se selezionata e dall’inizio se la traccia corrente è stata aperta singolarmente fuori dalla selezione. Una coda vuota o esaurita lascia l’editor aperto e mostra che la bozza è salvata. Lo stato di modifica collettiva mantiene il suo ambito esplicito.
- Come scelta progettuale, la barra mantiene **Select all X results**, **Clear** e il conteggio delle selezioni fuori filtro. **Select all X results** sostituisce la selezione con tutti i risultati dei filtri correnti, anche oltre le righe caricate. Il pulsante **Select loaded** viene rimosso. La lista continua a caricare e virtualizzare le righe come oggi.
- Rimuovere il dropdown **Artist** da Music library. La ricerca per artista, l’ordinamento Artist e gli altri filtri restano disponibili. Rimuovere il criterio Artist anche dalle viste salvate e dai filtri attivi delle sessioni precedenti, preservando gli altri criteri, l’ordinamento, le bozze e lo storico.

## Anteprima e spostamento

- **Review move** nella lista apre l’anteprima delle tracce selezionate, con il conteggio di quelle fuori filtro. Nell’editor apre l’anteprima dell’ambito mostrato, traccia corrente in modalità singola o gruppo in modalità collettiva. Gli ingressi di approvazione in lista e nell’editor confluiscono nell’anteprima. Music library conserva il flusso **Preview changes** per le modifiche ai file già finalizzati.
- **Review move** confronta tag, cover, nome e percorso. Mostra quanti file sono **Needs approval**, **Ready to move** o **Blocked**. Una traccia bloccata mostra il motivo e, quando correggibile lì, consente di modificare il nome. I conflitti fra le destinazioni proposte sono visibili anche prima di approvare i metadati. I tag si correggono tornando all’editor.
- **Approve N proposals** approva solo le tracce senza impedimenti allo spostamento che hanno una proposta assegnata senza avvisi da risolvere. **Approve this track** richiede un’azione esplicita sulla singola traccia e permette anche di approvare tag attuali o personalizzati senza una proposta, oppure un candidato con avviso dopo il confronto. L’approvazione persiste senza avviare lo spostamento. Una modifica a tag, cover o candidato invalida l’approvazione. La modifica del solo nome la conserva.
- **Confirm move of N tracks** si abilita quando almeno una traccia è approvata e valida e agisce solo sui file pronti, con le verifiche esistenti ripetute all’avvio dell’operazione. Le altre tracce restano in Inbox. Fallimenti, ripresa e annullamento continuano a usare History. Le bozze e le approvazioni già persistite restano valide secondo le regole attuali.

## Navigazione, scroll e aspetto

- Indietro e Avanti del browser seguono i passaggi fra Inbox, Music library, History, Settings e le anteprime. Il ritorno dall’anteprima ripristina la pagina di partenza, l’editor se era aperto, la traccia attiva e il contesto della lista. **Back to edit** segue lo stesso percorso. Il ripristino della navigazione usa il contesto di vista e mantiene le bozze e le modifiche persistite anche dopo un ricaricamento. L’autenticazione continua a proteggere le viste.
- Su desktop lo scroll di **Edit tags** si ferma ai limiti del pannello. Su telefono lo scroll della pagina rimane disponibile perché l’editor occupa lo spazio di lavoro.
- Il dialog della cover mostra l’immagine alla dimensione più grande consentita dallo spazio disponibile, anche ingrandendo le immagini piccole. Conserva proporzioni, controlli visibili e chiusura con tastiera, e restituisce il focus al punto di apertura.
- Lo switch esistente nella barra in alto permette sempre di passare tra Argento Light e Argento Dark con effetto immediato e persistente. La scelta del tema in **Settings** è rinviata. L’icona e l’etichetta identificano Spotify, Deezer, Discogs e MusicBrainz dove oggi compare la fonte, per esempio fra i risultati del matching e nelle impostazioni delle fonti. Gli stati importanti hanno testo e icone riconoscibili. I colori degli stati e delle fonti danno più risalto ai punti utili senza sostituire le palette Argento.

## Verifica

- Provare righe, checkbox, titoli e cover con mouse, touch e tastiera. Provare una selezione parziale, una fuori filtro e tutti i risultati oltre la finestra caricata. Verificare il termine della coda, un cambio di selezione durante la revisione e la riapertura di una vista salvata con il vecchio filtro Artist.
- Provare nello stesso Review move una proposta approvabile in gruppo, un match con avviso, una traccia senza match e un conflitto di nome. Verificare il salvataggio dell’approvazione, la correzione del nome, l’invalidazione dopo una modifica ai tag e lo spostamento delle sole tracce pronte. Provare anche Preview changes in Music library.
- Provare Indietro, Avanti, **Back to edit** e ricaricamento a partire sia dalla lista sia dall’editor, anche aprendo una traccia da History. Verificare posizione della lista, scroll ai limiti dell’editor, dialog della cover e leggibilità di Argento Light e Dark su desktop e telefono.
