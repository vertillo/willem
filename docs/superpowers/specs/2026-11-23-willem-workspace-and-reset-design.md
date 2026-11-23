# Willem · Workspace, scansione all’avvio e reset

## Obiettivo

Semplificare i messaggi di esito, rendere leggibile il comando di scansione in light, aggiungere l’ordine personalizzabile delle colonne e permettere un ripristino completo di Willem. Il disegno segue l’anteprima prima/dopo confermata il 23 novembre 2026. L’interfaccia mantiene le etichette in inglese, le palette On Air Acid Mint e la struttura attuale del confronto in **Review move**.

## Approcci e scelte

| Area | Alternative discusse | Scelta |
| --- | --- | --- |
| Reset | Ripristinare le preferenze, includere il lavoro in corso oppure ricreare tutto lo stato applicativo | Reset completo, inclusi storico e Undo |
| Cover | Spostare Remove cover in un menu oppure eliminare la possibilità di rimozione diretta | Eliminare il comando dall’app e dal prototipo |
| Colonne | Pannello con frecce oppure pannello più trascinamento delle intestazioni | Pannello con frecce |
| Feedback | Messaggi sopra l’elenco, toast o esiti consultabili | Toast per conferme brevi. History e Notifications per gli esiti del lavoro sui file |
| Densità | Mostrare i pulsanti di gruppo dopo la selezione oppure tenerli sempre accessibili | Tenere i pulsanti in vista. L’anteprima di seconda revisione mostra anche l’ordine attuale delle righe in Review move |

## Interfaccia

- **Inbox e Music library.** Rendere leggibile **Scan folders** sulla testata in light e dark, anche in hover, focus e durante la scansione. Sui telefoni compattare intestazione e comandi, portando il controllo del tema nella riga del marchio e mantenendo accessibile **Sign out**. Le destinazioni della navigazione hanno etichette visibili anche su telefono e uno stato corrente semantico. Nel titolo delle righe bloccate dell’Inbox mostrare il motivo breve quando la tabella è su uno schermo stretto.
- **Azioni di gruppo ed editor.** I pulsanti di gruppo restano visibili, con gli stati disattivati e il conteggio di selezione attuali. L’editor mantiene i comandi dei rispettivi flussi in vista, anche durante lo scorrimento dei campi. **Review move** continua a mostrare la tabella completa nella sequenza attuale, con le righe modificate evidenziate.
- **Columns.** Il pulsante è vicino alla tabella e apre un pannello con nome della raccolta, elenco nell’ordine corrente, frecce per spostare di una posizione e **Restore default order**. Ogni spostamento aggiorna subito intestazioni e celle, mantiene il focus sulla colonna e annuncia la nuova posizione. Escape chiude il pannello e restituisce il focus al pulsante. L’ordine è distinto per Inbox e Music library e resta nel browser come le larghezze. Checkbox e azioni rimangono ai lati, le larghezze seguono le colonne per chiave e l’ordinamento dei dati rimane indipendente dalla posizione. Le preferenze salvate vengono convalidate e le colonne introdotte da aggiornamenti appaiono nella sequenza predefinita fra quelle mancanti.
- **Feedback.** Riusare il toast di Settings per conferme brevi come `Draft saved.` e `No more selected tracks to review.`. Il toast è chiudibile, si annuncia senza spostare il focus e scompare dopo alcuni secondi. Rimuovere il banner di completamento dell’operazione sui file. Gli esiti restano consultabili in History e, per gli spostamenti notificati, in Notifications. I controlli di avanzamento, arresto e recupero rimangono disponibili. Gli errori che richiedono un intervento restano visibili con il dettaglio utile.
- **Cover.** L’editor offre **Use current cover**, **Upload image** e **Paste image**. Una nuova bozza può conservare o sostituire l’immagine. Una cover proposta non disponibile conserva quella incorporata. Una richiesta API di rimozione esplicita viene rifiutata con un messaggio che indica le azioni disponibili. Le vecchie bozze con rimozione esplicita vengono riportate alla cover originale e le anteprime interessate richiedono un nuovo confronto prima della scrittura. Gli esiti storici, il recupero di operazioni già avviate e Undo conservano i dati necessari a ripristinare fedelmente i file.

## Reset completo

### Esperienza

In fondo a Settings, dopo il gruppo **Save settings**, aggiungere **Reset Willem…**. Il dialogo indica che preferenze, selezioni, bozze, revisioni, notifiche, storico e Undo saranno cancellati e che l’indice verrà ricostruito dai file audio. Indica anche che i file audio, i loro percorsi e i tag e le cover già scritti restano come sono. Il comando richiede di digitare `RESET`, con un percorso di annullamento chiaro. Durante il reset la conferma è disattivata. Dopo la riuscita, il browser corrente apre Inbox con il tema di sistema e le colonne predefinite. Lo stato della nuova scansione compare con la UI esistente quando è in corso.

### Confini e integrità

- Il reset riguarda lo stato generato da Willem. Azzera indice, impostazioni, bozze, viste salvate, selezioni, ricerche e cache, anteprime, job, notifiche, storico e Undo, insieme agli artefatti di cover e Undo gestiti da Willem nella directory dati. La configurazione d’installazione, le credenziali Docker e provider, le directory configurate e il contenuto audio dei mount restano disponibili. Dopo il reset i file conservano nome, posizione, metadati e immagini incorporate.
- Usare una richiesta dedicata, autenticata, con le protezioni di origine e CSRF del workspace e la conferma verificata sul server. La chiamata preesistente per il ripristino delle sole preferenze conserva il proprio effetto. Il reset può partire quando scansioni, ricerche e operazioni sui file sono inattive e il journal è in uno stato terminale. Se un’operazione è attiva, in pausa o in recupero, la UI indica quale deve essere completata o annullata e il reset si può riprovare. Un upload in corso e le mutazioni concorrenti restano protetti dalla stessa esclusione del reset. Verificare lo stato dopo aver acquisito l’esclusione per impedire che il controllo e la cancellazione si sovrappongano a un avvio.
- Svuotare lo stato relazionale in un’unica transazione, conservando lo schema e ripristinando i valori iniziali. Registrare nella stessa transazione il reset in corso, la nuova generazione e la scansione da eseguire quando la pulizia sarà terminata. In caso di errore o riavvio durante la pulizia, mantenere le scritture e la scansione in attesa e riprendere lo stesso reset da dove si è interrotto. La UI mostra lo stato del reset e offre di riprovare la pulizia in caso di errore. Refresh, perdita della risposta e nuovo tentativo prima del termine recuperano lo stato del reset già avviato. La pulizia è delimitata alla directory dati. La nuova scansione parte una sola volta per reset e produce i consueti esiti.
- Il browser corrente riparte senza cache di sessione della UI, preferenze o riferimenti a editor e revisioni del vecchio workspace. Rinnovare l’accesso corrente e invalidare le altre sessioni già aperte, così le vecchie richieste di scrittura non ripristinano dati appena cancellati. Gli altri browser scartano le proprie preferenze di Willem quando rientrano e rilevano la nuova generazione. La generazione è distinta da quella dell’indice, che cambia anche durante la normale scansione.

## Scansione all’avvio

Nella verifica del 23 novembre, l’immagine è stata costruita e avviata in un Compose isolato con tre tracce sintetiche. Dopo ricreazione e login il job era completo e l’Inbox apriva senza errore. Le 27 scansioni registrate nel database locale erano complete. Il caso segnalato resta da riprodurre.

Il messaggio attuale copre tutti gli errori restituiti al job di scansione. Il server rifiuta la scansione quando il recupero lascia un’operazione sui file aperta. Un fallimento di scansione lascia inoltre intatto l’indice precedente perché l’aggiornamento è transazionale. Verificare su fixture distinte l’avvio riuscito, l’operazione sui file ancora aperta e il fallimento reale di lettura con indice precedente. Tracciare l’origine dell’esito prima di correggere il comportamento. Se il recupero occupa ancora i file, mostrare nell’area di avanzamento che la scansione all’avvio è in attesa e farla partire automaticamente dopo che il journal torna terminale. In Notifications compare l’esito finale della scansione. Distinguere nel log e nei messaggi questa attesa e gli errori effettivi di scansione, mantenendo i dati diagnostici al livello necessario. Verificare che un completamento reale venga riportato come tale dopo il login.

## Verifica e guide

- Verificare l’ordine personalizzato separato, riapertura, valori vecchi o invalidi, resize, sort e selezione, focus dopo il riordino e su schermi stretti. Controllare pulsanti, toast, esiti in History e Notifications, confronto dei tag e cover in light e dark con desktop e telefono emulato.
- Su sole copie di dati, preparare una raccolta con bozze, revisioni, selezioni, cover, job, notifiche, cache, preferenze e almeno un Undo. Provare conferma errata, reset concorrente con operazioni, pulizia interrotta e riavvio. Confrontare percorsi e digest dei file audio prima e dopo e verificare l’accesso con la stessa password e due browser.
- Aggiornare le guide correnti, `DESIGN.md`, `.impeccable/design.json` e la scheda della superficie, con risultati effettivi e collegamenti coerenti. Le specifiche storiche restano consultabili come documenti della loro data.

### Esito dell’implementazione

- I test Go verificano che un job bloccato dal journal attenda senza notifica di fallimento e raggiunga Complete con lo stesso ID. Lo scenario originario sull’installazione segnalata non è stato riprodotto. I log ora includono la categoria del fallimento.
- Gli smoke test Compose in accesso locale e con origine HTTPS verificano il reset, il riconoscimento della stessa richiesta dopo una risposta scartata e il recupero dopo il riavvio. I percorsi e i digest dei file di prova restano identici, e le vecchie sessioni, bozze, notifiche e operazioni sono rimosse.
- Chrome ha verificato l’ordine indipendente delle colonne, il focus, il contrasto della scansione, i pulsanti del gruppo, la perdita del banner dopo un vero spostamento su una copia e il dialogo del reset su telefono emulato.

- In una fixture con journal non terminale, la versione precedente mostrava un fallimento di scansione con l’indice già popolato. Il collaudo del nuovo comportamento in un container separato ha conservato l’indice precedente, rinviato la scansione e generato un solo esito finale con lo stesso ID. La pulizia rimuove soltanto gli artefatti riconosciuti, conservando file audio e directory anche se i mount condividono una directory sottostante.
