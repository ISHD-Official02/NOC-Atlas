# Guida WinMTR End-to-End v8.2.1

WinMTR mostra la perdita per ogni hop, ma non tutta la loss sugli hop intermedi è perdita reale verso il target finale.

Regole:

- Hop intermedio che non risponde ma gli hop successivi rispondono = probabile ICMP filtered/rate limited.
- Hop intermedio con loss ma final hop OK = warning informativo, non perdita end-to-end.
- Final hop con loss = perdita end-to-end/degraded route.
- Final hop non identificato = End-to-End Unknown.

Usa soprattutto:

- Final Hop Loss
- End-to-End Status
- WinMTR Confidence
- Explanation
