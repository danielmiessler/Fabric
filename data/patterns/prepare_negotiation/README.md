# Prepare a negotiation

Prepares an opening for a negotiation, financial or not, using the complete text of S-H 3-Step Negotiation, version 1.0, by Graham Harvey. It returns findings, a list of who is affected, and a declaration to review before sending.

Leave out anything you would not share with your configured model.

~~~sh
printf 'I run a small print shop. A supplier wants a two-year contract in place of our yearly one. I want steady prices and room to change volumes.' | fabric -p prepare_negotiation
~~~

The method is derived from [SHOPLITE 5.0](https://ciisr.org/APPRI/shoplite-5-0.md) (CC BY-SA 4.0), a longer protocol by the same author, which is linked and not included. Source: https://github.com/GrahamAHarvey/s-h-3-step-negotiation
