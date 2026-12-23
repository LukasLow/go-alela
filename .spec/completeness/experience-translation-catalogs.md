# Translation catalogs and locale fallback

Status: Open

People reading a site in a supported language need consistent translations, plural forms and a predictable fallback.

## Current behavior

Go template render functions take a request and props, so a project can pass localized strings into a view. The build does not provide catalog discovery, plural selection or a translation fallback chain. See [the renderer API](../../pkg/compiler/README.md) and [page loaders](../../pkg/live/page.go).

## Release decision

Choose supported locales and a catalog format. Define how missing messages and plural categories resolve, and localize text in server responses and browser interactions.

## Verification

Switch among supported languages, test singular and plural quantities, and remove one translation in a fixture to confirm the documented fallback.
