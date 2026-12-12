# Administrative authorization and Deepin Solid

The UI is unprivileged. Polkit handles authentication for the preparation action; the operating system may cache its authorization briefly. This action does not grant root execution or authorize package mutations. Restart uses systemd/logind authorization after explicit confirmation. No password is requested by the application or retained. A denied request does not prevent user-local tasks.

Deepin Solid protection remains unchanged. Deepin's documented APT/DPKG integration supports package installation with protection enabled. Future privileged mutations require a separately audited, root-owned mechanism with strict action scopes, plan validation and recovery. No automatic security toggle or root shell is provided.

Local installations without the assistant marker are identified by layout only and are never silently adopted as managed. With consent, they can be moved aside intact; their recovery copies remain external to automatic pruning. Unknown layouts are untouched. Independent selected components continue after a runtime failure once preflight has passed; errors are aggregated and reported individually.

Spanish and English are the primary UI languages. Other selectable language packs are partial previews, including Southern Quechua; they fall back to existing English or Spanish text. Community review is required, especially for legal and Quechua translations. Planned languages appear disabled. No translation service or network call is used.


## Mandatory installer gate

A successful system-managed authorization is required for the installer plan and installation. The application checks the live Polkit authorization again before either action. Cancelled, expired or unavailable authorization fails closed. The graphical manager remains unprivileged; future privileged operations require a separate, narrowly scoped mechanism. No password is collected.
