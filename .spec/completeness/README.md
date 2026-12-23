# Completeness review

Review each public origin independently. For www, check the page inventory, crawler rules, icons and accessible navigation. For app, check private pages, forms and recovery. For api, prioritize contracts, error responses and reconnect behavior. Record exclusions and their reasons. Optional features such as llms.txt and installability are product choices.

Use [WCAG 2.2](https://www.w3.org/TR/WCAG22/) for accessibility evaluation. A framework capability alone cannot establish that a site conforms.

## How to read the 75 topics

Each topic describes current behavior, a release decision and a suggested verification. These checks are a plan for the target deployment. Status describes framework support, independent of severity or whether an application passes. Reassess after framework changes.

- **Default** (1) — automatic within the scope described.
- **Opt-in** (23) — available through explicit configuration or a helper.
- **Partial** (27) — some controls exist and gaps remain.
- **Open** (10) — no dedicated implementation identified.
- **External** (14) — owned by the application, infrastructure or organization.

[Current publication model](../03-publication.md) · [Layout proposal](../04-project-layout.md)

## Crawling, metadata and publication

| Topic | Support |
| --- | --- |
| [Canonical URLs and aliases](discovery-canonical.md) | Opt-in |
| [Password manager discovery](discovery-change-password.md) | Opt-in |
| [Search descriptions](discovery-description.md) | Opt-in |
| [Dynamic page enumeration](discovery-dynamic-pages.md) | Partial |
| [RSS and Atom feeds](discovery-feeds.md) | Open |
| [Internal links and anchors](discovery-fragments.md) | Partial |
| [Language alternates](discovery-hreflang.md) | Open |
| [Structured data with JSON-LD](discovery-json-ld.md) | Partial |
| [llms.txt](discovery-llms.md) | Partial |
| [Private pages and noindex](discovery-noindex.md) | Partial |
| [Open Graph metadata](discovery-open-graph.md) | Partial |
| [Social preview images](discovery-preview-image.md) | Open |
| [Explicit public inventory](discovery-public-inventory.md) | Opt-in |
| [Moved pages and canonical redirects](discovery-redirects.md) | Partial |
| [robots.txt](discovery-robots.md) | Partial |
| [security.txt](discovery-security-contact.md) | Opt-in |
| [sitemap.xml](discovery-sitemap.md) | Partial |
| [Platform-specific sharing cards](discovery-social-cards.md) | Open |
| [Generated discovery documents and overrides](discovery-templates.md) | Partial |
| [Document titles](discovery-title.md) | Partial |
| [Well-known URL routing](discovery-well-known.md) | Partial |

## Icons and installed identity

| Topic | Support |
| --- | --- |
| [Brand consistency across sites](identity-brand-per-site.md) | Partial |
| [Browser favicon](identity-favicon.md) | Partial |
| [Manifest icon variants](identity-install-icons.md) | Partial |
| [Browser chrome and theme color](identity-theme-color.md) | Open |
| [Home screen touch icon](identity-touch-icon.md) | Open |

## Accessibility, performance and interaction

| Topic | Support |
| --- | --- |
| [Static asset delivery and cache behavior](experience-asset-delivery.md) | Partial |
| [Writing direction and bidirectional text](experience-bidirectional-text.md) | External |
| [Client and WASM execution cost](experience-browser-runtime-performance.md) | Opt-in |
| [Browser smoke checks](experience-browser-smoke.md) | Partial |
| [Accessible canvas experiences](experience-canvas-accessibility.md) | Partial |
| [Contrast and non-color cues](experience-contrast.md) | External |
| [Control names, roles and states](experience-control-names.md) | Opt-in |
| [Document language and title](experience-document-language.md) | Opt-in |
| [Empty collections and no search results](experience-empty-states.md) | Opt-in |
| [Errors, missing pages and recovery](experience-error-states.md) | Partial |
| [Focus after opening and updating UI](experience-focus-management.md) | Partial |
| [Form labels and autofill](experience-form-labels.md) | Opt-in |
| [Native form submission and enhancement](experience-form-progressive.md) | Opt-in |
| [Validation and recoverable field errors](experience-form-validation.md) | Opt-in |
| [Text alternatives for images](experience-image-alternatives.md) | Opt-in |
| [Keyboard access and order](experience-keyboard.md) | Opt-in |
| [Accessible status announcements](experience-live-announcements.md) | Opt-in |
| [Efficient live updates](experience-live-update-cost.md) | Opt-in |
| [Loading and pending feedback](experience-loading-states.md) | Partial |
| [Localized numbers, dates and units](experience-locale-formatting.md) | External |
| [Locale selection and language URLs](experience-locale-selection.md) | External |
| [Captions and media alternatives](experience-media-alternatives.md) | External |
| [Mobile menus, overlays and on-screen keyboards](experience-mobile-overlay.md) | Opt-in |
| [Offline support and service worker lifecycle](experience-offline.md) | Open |
| [Performance budgets and measurement](experience-performance-budgets.md) | External |
| [Progressive enhancement and JavaScript failure](experience-progressive-enhancement.md) | Opt-in |
| [Browser installation and standalone launch](experience-pwa-installability.md) | Partial |
| [Reduced motion](experience-reduced-motion.md) | Opt-in |
| [Responsive images and visual stability](experience-responsive-images.md) | Partial |
| [Headings and landmarks](experience-semantic-landmarks.md) | External |
| [Server-rendered performance](experience-server-rendering-performance.md) | Default |
| [Touch targets and gesture alternatives](experience-touch-interaction.md) | Opt-in |
| [Translation catalogs and locale fallback](experience-translation-catalogs.md) | Open |
| [Viewport and mobile reflow](experience-viewport.md) | Opt-in |
| [Web app manifest](experience-web-manifest.md) | Opt-in |

## Service delivery and product obligations

| Topic | Support |
| --- | --- |
| [Versioned API contract](service-api-contract.md) | Partial |
| [API reference and examples](service-api-docs.md) | Open |
| [Optional tracking controls](service-consent.md) | External |
| [Listener and public origin mapping](service-domain-ports.md) | Partial |
| [Missing pages and HTTP failures](service-errors.md) | Partial |
| [Publisher identification and terms](service-legal-identity.md) | External |
| [Reconnect and state recovery](service-live-recovery.md) | Partial |
| [Liveness endpoint](service-liveness.md) | Opt-in |
| [Service measurements](service-observability.md) | External |
| [Privacy information](service-privacy-notice.md) | External |
| [Product contact and help](service-product-contact.md) | External |
| [Readiness and draining](service-readiness.md) | Open |
| [Release and rollback](service-rollback.md) | External |
| [Transactional email delivery](service-transactional-mail.md) | External |
