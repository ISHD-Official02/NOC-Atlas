# CHANGELOG_v8.2.0

## Nuovo
- Definitive Measurement Reliability.
- Measurement Confidence per target.
- Possible self-induced loss detection.
- Diagnostica separata per Packet Loss RAW, DNS error, timeout, backpressure skip e scheduler delay.
- Target Reliability Report.
- Reliability Dashboard.
- External ping/tracert validation con protezione command injection.
- Clean Runtime Folder per EXE-only.

## Corretto
- DNS error e test non inviati non incrementano più la perdita ICMP RAW.
- Backpressure/skip scheduler sono separati dalla packet loss.
- Dettagli Packet Loss spiegano perché una misura è affidabile o sospetta.

## Invariato
ICMP raw, WinMTR raw, Sent/Recv per pacchetti realmente inviati, WinMTR decimale, LAN Production, RAM retention, Operations Intelligence, Target Inventory, screenshot WYSIWYG, CSV e temi.
