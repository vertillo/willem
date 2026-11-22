# Match, cover e selezione in Willem

## Obiettivo

Rendere prevedibili le azioni su match e cover e facilitare la revisione delle tracce selezionate. Il lavoro riguarda Inbox e Music Library in produzione e il comportamento condiviso con il prototipo. Si mantengono i componenti di Willem e le etichette in inglese, con verifica su desktop e telefono, in light e dark.

## Approcci

- L’applicazione immediata con `Use this match` e `Reapply match` riduce i passaggi, ma sostituisce le modifiche manuali della bozza al clic.
- L’utente ha scelto di chiedere conferma solo quando l’applicazione sostituirebbe modifiche manuali. Dopo la conferma si usa lo stesso comportamento di applicazione in entrambi i casi, sia per un nuovo match sia per quello già selezionato.

## Match e cover

- **Applicazione del match.** `Use this match` applica un match diverso e `Reapply match` riapplica quello selezionato. Entrambe le azioni ripartono dai tag e dalla cover di quel match, azzerando le modifiche manuali ai tag (compresi i campi svuotati) e le scelte manuali della cover (upload, rimozione o scelta della cover nel file). Prima di azzerarle, chiedere conferma e indicare se sono coinvolti i tag, la cover o entrambi. Annullare lascia intatta la bozza. La conferma riguarda la traccia corrente e l’applicazione è atomica sulla sua bozza. Il nome file personalizzato appartiene alla revisione dello spostamento. I file audio vengono aggiornati durante l’applicazione finale delle modifiche.
- **Cover nel file.** In `Edit metadata`, affiancare `Use current cover` alla cover `In file` quando presente. L’azione usa la cover già incorporata come proposta, anche dopo `Remove cover`, e vale per la traccia in revisione. Se successivamente si riapplica il match, dopo conferma torna la cover del match. Quando il match è privo di una propria cover, la proposta mantiene la cover già incorporata, se presente.
- **Popup.** All’apertura, mostrare un segnaposto con `Loading cover…` finché l’immagine viene visualizzata. Provare la miniatura se la versione più grande fallisce e mostrare l’errore esistente se falliscono entrambe. Consentire la chiusura cliccando sullo sfondo, con `Close` o con Escape. Il clic sull’immagine lascia aperto il popup. Alla chiusura il focus torna al controllo di apertura, se ancora presente.
- **Review move.** Mostrare `Spotify · Similarity 66/100` se manca la versione. Quando presente, inserire la versione tra provider e similarità con un separatore per lato.

## Azioni e tabella

- **Barra di gruppo.** Mantenere visibili `Find matches`, `Edit selected`, `Clear selection` e, in Inbox, `Review move`. In assenza di selezione o quando l’azione è indisponibile, disabilitare il pulsante con lo stile neutro del tema. Il riepilogo continua a indicare quante tracce sono selezionate e quante sono fuori dal filtro corrente.
- **Selected only.** Aggiungere un toggle vicino alle azioni di selezione in entrambe le raccolte. Mostra l’intersezione tra la selezione e i filtri attivi, con lo stesso ordinamento e la stessa paginazione della tabella normale. In produzione calcolare l’intersezione sul server usando la selezione esistente, così entrano anche le tracce fuori dalla pagina caricata. Le azioni di gruppo continuano a operare sull’intera selezione. La checkbox dell’intestazione agisce sul risultato visibile del filtro, comprese le pagine successive. Se nella vista filtrata non restano tracce, lasciare il toggle raggiungibile e permettere di tornare alla vista ordinaria, conservando ricerca e filtro di stato.
- **Format.** Sostituire il menu dei formati e la riga sotto il titolo con una colonna compatta `Format` in entrambe le raccolte. Ordina l’intero risultato ed è ridimensionabile come le altre colonne. Conservare le larghezze salvate delle colonne esistenti e lo scorrimento orizzontale su schermi stretti. Le viste salvate con il vecchio filtro formato si aprono senza quel filtro nella nuova UI.

## Verifica

- Coprire applicazione e riapplicazione con tag riscritti e svuotati, cover caricata o rimossa, scelta della cover incorporata, annullamento della conferma e salvataggi della bozza in corso.
- Verificare popup con risposta lenta, miniatura di riserva, doppio errore, clic interno ed esterno, Escape e ripristino del focus.
- Verificare la barra con e senza selezione, il toggle con ricerca e stato attivi su più pagine, la rimozione dell’ultima selezionata visibile, l’ordinamento per formato e il ripristino delle larghezze esistenti.
