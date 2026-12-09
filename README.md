# LEVEL Adapter

De adapter biedt de MijnBO OpenAPI 4.1.0 aan en stuurt gegevensaanvragen door naar de LEVEL bron-API. De bron ontvangt hetzelfde JSON-bericht en het succesvolle antwoord wordt doorgegeven.

## Configuratie

| Omgevingsvariabele | Flag | Omschrijving |
| --- | --- | --- |
| `SOURCE_SYSTEM_URL` | `--source-system-url` | Basis-URL van de bron, zonder omgeving en gemeentecode. |
| `OMGEVING_NAAM` | `--omgeving-naam` | Omgevingsnaam voor de `Omgeving-Naam`-header. |
| `GEMEENTE_CODE` | `--gemeente-code` | Gemeentecode als enkel padsegment. |
| `SOURCE_API_KEY` | — | Verplichte API-key voor de `ApiKey`-header naar LEVEL. Gebruik een geheime omgevingsvariabele. |
| `LISTEN_ADDRESS` | `--listen-address` | Luisteradres; standaard `0.0.0.0:80`. |
| `LOG_LEVEL` | `--log-level` | `debug`, `info` (standaard) of `warn`. |
| `LOG_TYPE` | `--log-type` | `live` voor JSON (standaard) of `local` voor tekst. |
| `CLAIMS_TIMEOUT` | `--claims-timeout` | Positieve tijdsduur voor gegevensaanvragen, standaard `20s`. |
| `HEALTH_TIMEOUT` | `--health-timeout` | Positieve tijdsduur voor bron-healthchecks, standaard `10s`. |

Een flag heeft voorrang boven de bijbehorende omgevingsvariabele. De bron-URL, omgevingsnaam, gemeentecode en API-key zijn verplicht. De bronroutes zijn `/{gemeente}/mijnbetaaloverzicht/v4/financial_claims_source_information` en `/{gemeente}/mijnbetaaloverzicht/health`. De adapter stuurt de omgevingsnaam in de `Omgeving-Naam`-header en de API-key in de `ApiKey`-header bij beide bronaanroepen.

De adapter biedt `/health`, `/v4/openapi.yaml`, `/v4/openapi.json` en `POST /v4/financial_claims_source_information`. `/health` controleert de adapter zelf; de aanvullende route `/health/check` geeft de status en body van de bron door. Een mislukte bronaanroep geeft 502. Aanvragen met ongeldige JSON of een BSN dat niet uit precies negen cijfers bestaat krijgen 400. BSN, API-key en berichtinhoud worden niet gelogd.

Voor Helm stel `sourceSystemUrl`, `omgevingNaam` en `gemeenteCode` in. Stel `sourceApiKeySecret.name` in op de naam van een bestaande Kubernetes Secret in dezelfde namespace; `sourceApiKeySecret.key` is standaard `apiKey`. Plaats de sleutel niet in Helm-values. De Secret moet vooraf bestaan. Bij wijziging van de sleutel is een herstart van de pods nodig, omdat omgevingsvariabelen niet automatisch wijzigen. Zie `helm/values.yaml` voor logging en time-outs. Stel `readinessTimeoutSeconds` hoger in dan `healthTimeout`, zodat Kubernetes de broncontrole voldoende tijd geeft.

## Testen met de FCID View Validator

De adapter levert een **FCSID**: brongegevens met gebeurtenissen. De FCID View Validator toont een samengesteld **FCID** met financiële zaken. Een FCSID kan daarom niet rechtstreeks met `Render UI` worden weergegeven: de validator verwacht onder meer `body.aangeleverd_door`. Gebruik de verzamelcomponent (`fcid-assembler-service`) tussen de adapter en de validator.

1. Start de adapter met een LEVEL-testomgeving en testgegevens. Controleer eerst of `POST /v4/financial_claims_source_information` een FCSID met de verwachte gebeurtenissen voor een test-BSN teruggeeft.
2. Configureer de `fcid-assembler-service` met de adapter als source system, een OIN, ten minste één contactoptie en de relevante `types`. Raadpleeg `experiments/fcid-assembler-service/README.md` in de Mijn Betaaloverzicht-broncode voor de beschikbare instellingen. De verzamelcomponent roept de adapter aan en maakt een FCID.
3. Vraag dat FCID met het test-BSN op via `POST /v4/financial_claims_information` van de verzamelcomponent. Deze versie van de verzamelcomponent vereist een `Authentication`-header met zijn eigen API-key; dat is een andere sleutel dan `SOURCE_API_KEY` van de adapter. Voorbeeld in PowerShell, met een al ingestelde `ASSEMBLER_API_KEY` en een fictief test-BSN:

   ```powershell
   $requestBody = @{ bsn = '<test-bsn>' } | ConvertTo-Json -Compress
   $fcid = Invoke-RestMethod -Method Post `
     -Uri 'http://localhost:8080/v4/financial_claims_information' `
     -Headers @{ Authentication = $env:ASSEMBLER_API_KEY } `
     -ContentType 'application/json' -Body $requestBody
   $fcid | ConvertTo-Json -Depth 100
   ```

   Vervang de URL door die van je eigen testomgeving. Controleer de beschikbaarheid van de bron in het antwoord: een FCID met een bron op `STORING` kan nog steeds HTTP 200 teruggeven.
4. Open de FCID View Validator uit `vorderingenoverzicht/fcid_view_validator`, plak de FCID-JSON in **Data renderer** en kies **Render UI**. Controleer of de zaken en bedragen overeenkomen met de testgegevens. De validator kan ook zelf een URL aanroepen via **Fetch data**, maar de aanwezige client stuurt geen `Authentication`-header mee; rechtstreeks ophalen bij deze beveiligde versie van de verzamelcomponent werkt daarom niet zonder aanvullende inrichting. Handmatig plakken omzeilt die beperking.

Dit is een visuele controle van het samengestelde document, geen volledige automatische OpenAPI-validatie van het FCSID en geen bewijs dat alle brongegevens inhoudelijk juist zijn. Gebruik uitsluitend testgegevens. De end-to-endtest met een LEVEL-testomgeving moet nog worden uitgevoerd.
