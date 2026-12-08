# LEVEL Adapter

De adapter biedt de MijnBO OpenAPI 4.1.0 aan en stuurt gegevensaanvragen door naar de LEVEL bron-API. De bron ontvangt hetzelfde JSON-bericht en het succesvolle antwoord wordt doorgegeven.

## Configuratie

| Omgevingsvariabele | Flag | Omschrijving |
| --- | --- | --- |
| `SOURCE_SYSTEM_URL` | `--source-system-url` | Basis-URL van de bron, zonder omgeving en gemeentecode. |
| `OMGEVING_NAAM` | `--omgeving-naam` | Omgevingsnaam als enkel padsegment. |
| `GEMEENTE_CODE` | `--gemeente-code` | Gemeentecode als enkel padsegment. |
| `SOURCE_API_KEY` | — | Verplichte API-key voor de `ApiKey`-header naar LEVEL. Gebruik een geheime omgevingsvariabele. |
| `LISTEN_ADDRESS` | `--listen-address` | Luisteradres; standaard `0.0.0.0:80`. |
| `LOG_LEVEL` | `--log-level` | `debug`, `info` (standaard) of `warn`. |
| `LOG_TYPE` | `--log-type` | `live` voor JSON (standaard) of `local` voor tekst. |
| `CLAIMS_TIMEOUT` | `--claims-timeout` | Positieve tijdsduur voor gegevensaanvragen, standaard `20s`. |
| `HEALTH_TIMEOUT` | `--health-timeout` | Positieve tijdsduur voor bron-healthchecks, standaard `10s`. |

Een flag heeft voorrang boven de bijbehorende omgevingsvariabele. De bron-URL, omgevingsnaam, gemeentecode en API-key zijn verplicht. De bronroutes zijn `/{omgeving}/{gemeente}/mijnbetaaloverzicht/v4/financial_claims_source_information` en `/{omgeving}/{gemeente}/mijnbetaaloverzicht/health`. De adapter stuurt de API-key in de `ApiKey`-header bij beide bronaanroepen.

De adapter biedt `/health`, `/v4/openapi.yaml`, `/v4/openapi.json` en `POST /v4/financial_claims_source_information`. `/health` controleert de adapter zelf; de aanvullende route `/health/check` geeft de status en body van de bron door. Een mislukte bronaanroep geeft 502. Aanvragen met ongeldige JSON of een BSN dat niet uit precies negen cijfers bestaat krijgen 400. BSN, API-key en berichtinhoud worden niet gelogd.

Voor Helm stel `sourceSystemUrl`, `omgevingNaam` en `gemeenteCode` in. Stel `sourceApiKeySecret.name` in op de naam van een bestaande Kubernetes Secret in dezelfde namespace; `sourceApiKeySecret.key` is standaard `apiKey`. Plaats de sleutel niet in Helm-values. De Secret moet vooraf bestaan. Bij wijziging van de sleutel is een herstart van de pods nodig, omdat omgevingsvariabelen niet automatisch wijzigen. Zie `helm/values.yaml` voor logging en time-outs. Stel `readinessTimeoutSeconds` hoger in dan `healthTimeout`, zodat Kubernetes de broncontrole voldoende tijd geeft.

#TODO: 
View validator. die kan direct bij de source system, die moet afgetrapt worden. dat moet ik hiertegen aan valideren. Hoe wat moet ik nog uitzoeken. `..\mijn-betaaloverzicht\vorderingenoverzicht\fcid_view_validator`
