# willem — Modifica rapida delle tracce

Stato: approvata.

## Obiettivo

Aprire, cercare e rivedere le tracce con meno passaggi, mantenendo visibili le azioni dell’editor. Il prototipo conserva il layout Argento, le etichette inglesi, la lista virtualizzata e le operazioni simulate.

## Approcci

- **Azioni dirette su desktop, scelta dell’utente.** Mostrare **Edit tags** e **Find match** sulla riga. Su schermi stretti raccogliere le due voci in un menu raggiungibile da tastiera e touch. Le azioni dirette costano spazio nella tabella, ma consentono di modificare o cercare con un clic.
- **Titolo e menu.** Il titolo apre l’editor e la ricerca è nel menu a ogni larghezza. Occupa meno spazio, con un passaggio in più per avviare il matching.

## Comportamento

- **Formati demo.** Mostrare MP3, FLAC, M4A e WAV nei dati e nei filtri. Adeguare le sessioni esistenti sostituendo OGG con FLAC, OPUS con M4A e AIFF con WAV nei dati sintetici e nei relativi percorsi, compresi gli snapshot per ripresa e annullamento. Conservare ID, metadati, bozze, selezioni e storico. Un filtro attivo, salvato o ripristinato dal browser su un formato ritirato torna a **All formats**. Le sostituzioni riguardano esclusivamente i dati della demo.
- **Footer dell’editor.** Su desktop l’altezza del pannello tiene conto della posizione nel viewport anche a inizio pagina. I campi scorrono e le azioni restano visibili. Su telefono l’editor scorre con la pagina e il footer rimane raggiungibile. Verificare anche finestre basse e pulsanti su più righe.
- **Navigazione tra tracce.** Nell’editor di una selezione, aggiungere **Previous**, **Next** e la posizione nella selezione, con il menu esistente per saltare a una traccia. L’ordine segue i risultati, con le tracce fuori filtro in fondo. I controlli passano alla modalità singola, mantengono la scheda attiva e le bozze e si fermano agli estremi. **Save & next** conserva la sua funzione di avanzamento alla successiva selezionata da rivedere in Inbox.
- **Scroll della tabella.** Lo scorrimento verticale passa alla pagina quando la tabella raggiunge un estremo. L’editor desktop mantiene lo scroll indipendente. La posizione della lista resta recuperabile con Indietro, Avanti e ritorno dall’anteprima.
- **Azioni per riga.** **Edit track** apre la scheda dei tag sulla traccia cliccata in modalità singola. Se la traccia fa parte di una selezione multipla, si può passare alle altre tracce selezionate. **Find match** apre **Matches** e avvia la ricerca solo per la traccia della riga. Entrambe mantengono le spunte e rispettano un’operazione in corso. **Edit selected (N)** apre il gruppo dalla barra della selezione. Per modificare il gruppo insieme si attiva **Edit all N selected tracks**. Un clic sul titolo alterna la selezione della riga. Le azioni hanno nomi accessibili e focus visibile. La resa compatta mantiene leggibili titolo, stato e controlli anche con l’editor aperto.

## Verifica

Provare dal browser Inbox e Music library, con desktop ampio, finestra bassa e telefono, in Argento Light e Dark. Verificare le azioni dalla riga, la selezione con tracce fuori filtro, la conservazione delle bozze, il footer all’apertura dalla cima, il passaggio di scroll ai bordi e il ripristino dall’anteprima. Aggiungere un test di migrazione con bozze, filtri e snapshot precedenti.
