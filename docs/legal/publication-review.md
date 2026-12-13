# Legal and publication review checklist

Status: development draft, not legal clearance. No claim of worldwide compliance or certification is made. Before distribution, a qualified reviewer should confirm applicability and current local implementation in the intended markets.

## Independent identity and intellectual property

- Use original application icons and artwork. Identify Intel products by their actual upstream names only. Do not distribute official Intel logo assets or reproduce its brand as our product name without written permission. See https://www.intel.com/content/www/us/en/legal/trademarks.html and https://www.intel.com/content/www/us/en/support/articles/000015080/programs.html.
- Keep the full Apache-2.0 text, required attribution notices and third-party copyright records. The patent and trademark provisions of Apache-2.0 do not grant general third-party rights: https://www.apache.org/licenses/LICENSE-2.0.html (sections 3, 4, 6–9).
- Record source, version, checksum, license, notices and obligations for each exact distributed artifact, including embedded Go code, native launcher, icon assets and every redistributed dependency. Review LGPL linkage/source obligations, codec patents, firmware and any non-free components separately. Do not infer permission solely from an upstream repository's top-level license. See dependency-inventory.md and redistribution-policy.md.
- Do not claim WHQL, Intel, Khronos, CE or other certification without the relevant documented basis. A passing test is not certification.

## Jurisdictional review (non-exhaustive)

- Peru: evaluate applicability of Law 29571 (Consumer Protection and Defense Code), especially articles 49–50 on unfair terms, and applicable civil law and personal data rules. Official publication: https://busquedas.elperuano.pe/dispositivo/NL/538113-1 . Do not purport to exclude non-waivable liability.
- EU/EEA: evaluate national implementation and scope of Directive (EU) 2024/2853 (product liability, including the non-commercial open-source exclusion) and Regulation (EU) 2024/2847 (Cyber Resilience Act, including open-source steward obligations where applicable). Review how distribution, monetization, funding, integration and support actually operate; do not assume exemptions apply. https://eur-lex.europa.eu/eli/dir/2024/2853/oj and https://eur-lex.europa.eu/eli/reg/2024/2847/oj . If personal data is processed, evaluate GDPR scope, lawful basis, minimization, consent and rights: https://eur-lex.europa.eu/eli/reg/2016/679/oj .
- UK: evaluate applicability of Consumer Rights Act 2015, notably sections 47 and 65. https://www.legislation.gov.uk/ukpga/2015/15/section/47 and https://www.legislation.gov.uk/ukpga/2015/15/section/65 .
- United States and other markets: review local/state contract, tort, consumer, privacy, intellectual property, export and product liability requirements before distribution. No universal choice-of-law or waiver is asserted. Obtain market-specific advice.
- Donations: maintain voluntary contributions outside the application. Review their actual legal, commercial and tax implications before accepting them; open-source licensing or donation-only funding does not itself establish immunity or noncommercial status everywhere.

## Operational release gates

- Review terms, local-language legal translations and independent branding. Document informed authorization before privileged changes, and safe failure/rollback. Never make authentication credentials available to the UI.
- Keep automatic telemetry disabled. Before any future optional reporting, document controller, recipients, fields, purpose, lawful basis, retention, transfers, security and withdrawal/deletion mechanisms as applicable; require separate informed opt-in and report preview. Do not send reports to Intel automatically or imply a partnership or ingestion endpoint.
- Validate exact package contents and notices, SBOM, vulnerability checks, signatures, security reporting, recovery, installer authorization and test results. Preserve build provenance. Complete the artifact-specific review before lifting the existing release block.

This checklist is not an exhaustive inventory of laws, legal advice, a warranty, or a defense against claims. It must be reviewed when the distribution model, dependencies, features or markets change.
