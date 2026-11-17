# Verifica del prototipo willem

Il prototipo implementa la libreria continua, l’editor, l’anteprima, l’applicazione simulata e lo storico con undo. Il layout A mantiene la tabella accanto all’editor su desktop e apre l’editor come vista dedicata su telefono. Argento è disponibile in tema chiaro e scuro.

## Evidenza

- 53 test Node passati e build Vite senza warning. Bundle gzip circa 41,33 kB JavaScript e 4,68 kB CSS. Questi dati riguardano il prototipo web.
- Il browser-tester ha verificato login con sola password, filtri, selezione oltre le righe caricate, caricamento progressivo, anteprima M4A, applicazione e due undo sulla stessa traccia. Ha verificato anche le cover JPEG e PNG e gli errori per SVG e file illeggibile, oltre all’esclusione di OGG.
- Su 100.000 tracce sintetiche sono state osservate 20 righe nel DOM e 20 elementi in cache raggiungendo il fondo. Questo scenario è di sola lettura e non è un benchmark del backend.
- Controllo numerico di 10 coppie testo/sfondo per tema. Minimi 4,93:1 in light e 5,72:1 in dark sulle coppie controllate. Detector statico Impeccable senza rilievi.
- Il browser-tester ha confermato che Select loaded seleziona 12 righe quando ne sono dichiarate 12 e che il focus entra nell’editor e torna al titolo all’uscita.

- Il browser-tester ha verificato il recupero di un batch dopo refresh al quarto file su otto. La ripresa ha prodotto sette esiti riusciti e un fallimento simulato. La nuova anteprima includeva solo il file fallito.
- Nessuno scorrimento orizzontale a 360, 390, 768 e 1440 px in entrambi i temi. Il browser-tester ha verificato la leggibilità dell’editor aperto a 390 e 768 px. A 360 px in tema scuro, la lista ha confermato assenza di overflow, checkbox di 44 × 44 px e titoli di almeno 85 × 44 px.
- Nell’anteprima statica Chrome ha confermato che Retry loading ripristina la libreria dopo un errore simulato e che un nuovo batch rimuove la voce storica più vecchia quando la quota virtuale è quasi piena.
- Sviluppo e anteprima della build verificati su 127.0.0.1:1846. Entrambi rifiutano un secondo avvio se la porta è occupata.

## Limiti

Il codice è stato riesaminato dall’implementatore, come previsto dal vincolo di usare un subagent solo per UI/UX. Le catture persistenti richieste a Chrome DevTools sono state rifiutate dal suo controllo dei percorsi. La quota di 5 GB è simulata. I file audio e le fonti musicali reali sono fuori dal perimetro del prototipo.
