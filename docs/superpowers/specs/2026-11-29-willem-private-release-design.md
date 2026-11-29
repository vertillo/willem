# Rilascio privato di Willem

## Obiettivo

Rendere scaricabile l’immagine Docker esatta verificata dalla CI per ogni versione di Willem. Il primo rilascio è `0.1.0` e l’aggiornamento dell’installazione resta manuale.

## Approcci

- **Tag Git e build locale.** Richiede poca configurazione, ma ogni nuova build va verificata prima dell’uso.
- **Tag Git e pubblicazione automatica su GHCR privato.** Scelta concordata. La CI pubblica l’immagine dopo le verifiche. Chi installa può scaricarla per digest e sapere quale build sta usando.

## Flusso

1. Pubblicare un tag Git `MAJOR.MINOR.PATCH` senza prefisso `v` su un commit con CI verde. Il tag avvia il workflow di rilascio. I push ordinari e le pull request continuano a eseguire la CI.
2. Costruire l’immagine `linux/arm64` su un runner nativo e verificare quella stessa immagine con i controlli esistenti di build, smoke test, ripristino e audit. `linux/arm64` è il formato proposto per il primo pacchetto. La CI ordinaria continua a verificare anche `linux/amd64`.
3. Dopo tutti i controlli, pubblicare l’immagine nel pacchetto privato `ghcr.io/vertillo/willem`, con il tag numerico della release. Creare le note di rilascio nel repository privato con commit, architettura e riferimento completo al digest. Conservare il digest pubblicato anche quando un tentativo successivo deve completare le sole note di rilascio.
4. Installare manualmente usando il riferimento per digest in `WILLEM_IMAGE`. Seguire la guida operativa per backup, upgrade e rollback coerente di stato e audio.

## Verifica e documentazione

Prima della pubblicazione, verificare che una push ordinaria o una pull request esegua solo la CI e che la pubblicazione richieda un tag di versione valido e tutti i controlli verdi. Per la prima release verificare la visibilità privata del pacchetto e scaricare l’immagine per digest. Eseguire il collaudo su dati di prova prima dell’aggiornamento dell’installazione. Aggiornare README, guida operativa e checklist di rilascio con i passaggi effettivi e il risultato del collaudo.
