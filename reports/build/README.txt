NOC Material Pro Network Suite v10.0.85 Windows NOC Command Center Chrome Android Final One Finger Horizontal Scroll Controller Fix

Versione: 10.0.85-windows-chrome-android-final-one-finger-horizontal-scroll-controller-fix

Scopo v10.0.85:
Risolvere alla radice lo scroll orizzontale a UN SOLO DITO su Chrome Android eliminando la sovrapposizione tra vecchio scroll nativo e fallback Pointer Events.

Comportamento richiesto:
1 dito orizzontale = tabella scorre.
1 dito verticale = pagina scorre.
2 dita = NON necessarie per lo scroll della tabella; il multi-touch resta disponibile per il browser/pinch zoom.

Base: v10.0.84.

Modifiche principali:
- unico controller Touch Events per asse X su Chrome Android;
- rimosso Pointer Events/pointer capture dal percorso della tabella;
- preventDefault esclusivamente dopo lock orizzontale a un dito;
- vecchi runtime marker v10.0.82/v10.0.84 disattivati e relativi selettori CSS rimossi dal layer finale;
- attivazione non subordinata al vecchio gate v10.0.82;
- nessuna modifica al backend o al motore di monitoraggio.
