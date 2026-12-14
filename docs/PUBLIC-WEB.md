# Public website releases

The public repository builds and publishes its own site from public-latest on a standard Ubuntu runner. Only this repository and the existing public Cloudflare Worker are needed. Build inputs come from the approved hashes in web/catalog.json. The site URL and Google Drive client remain in site.config.json.

## Setup

Create the public-web deployment environment in the repository settings. Limit deployment branches to main. Store CLOUDFLARE_ACCOUNT_ID and CLOUDFLARE_API_TOKEN as environment secrets. Use a dedicated token for the target account with Workers Scripts edit permission. Keep production secrets out of builds in pull requests. Restrict write access to trusted maintainers.

## Publish

1. Publish the reviewed modules, launchers, source, collection and catalog.json on public-latest. Keep web/catalog.json in sync with those modules.
2. In Actions, choose Public website and run on main. Leave deploy unchecked to preview the build. Check deploy to ship. Alternatively change web/publish.request through a reviewed main merge. The regular Release workflow can call the same deployment with deploy enabled.
3. Inspect the check of the live site. It compares the launcher catalog, site data, home, saves and each game entry with the build. If only the live check fails, verify the public URL before retrying. A deployment might have completed.
4. For a credential failure, correct the public-web environment secrets and re-run the failed job on the current main revision. A new request can also use the manual workflow.

No paid runner, extra Actions artifact, paid plan, new Worker, custom route, or save migration is required. The site build stops when a module, hash, required download or Drive configuration is missing.
