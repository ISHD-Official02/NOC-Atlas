# WinMTR End-to-End Accuracy Report v8.2.1

La v8.2.1 distingue:

- Hop Loss
- Intermediate ICMP Filtered
- Final Hop Loss
- End-to-End Status
- Route OK
- Route Degraded
- WinMTR Confidence

Regola chiave:

Un hop intermedio al 100% loss non è perdita end-to-end se gli hop successivi e il final hop rispondono.

Test automatici aggiunti:

- Hop intermedio non risponde, final hop OK -> End-to-End OK.
- Final hop perde -> End-to-End Degraded.
