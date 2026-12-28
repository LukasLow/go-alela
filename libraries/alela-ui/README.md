# Alela UI

This independent Go module ships Button, Badge, Card, Disclosure, CheckIcon
and PlusIcon. Use the framework checkout to preview it or generate a reference.

```sh
make build
.bin/alela playground libraries/alela-ui
.bin/alela libdocs libraries/alela-ui
```

To try this module from a sibling app before a release, run these commands
from the app root with the built CLI on PATH.

```sh
go mod edit -replace=github.com/LukasLow/go-alela/libraries/alela-ui=../go-alela/libraries/alela-ui
alela add github.com/LukasLow/go-alela/libraries/alela-ui@v0.0.0
```

```html
<use>ui "github.com/LukasLow/go-alela/libraries/alela-ui"</use>
<ui.Card title="Inbox">
  <ui.Badge tone="success"><ui.CheckIcon/> Synced</ui.Badge>
  {#snippet footer}<ui.Button><ui.PlusIcon/> Add</ui.Button>{/snippet}
</ui.Card>
```

Override `--ui-primary`, `--ui-on-primary`, `--ui-tint`, `--ui-line`,
`--ui-surface` and `--ui-radius` in your app stylesheet. The components
include defaults. Decorative icons need adjacent text or an accessible label
on their parent control. See `alela docs libraries` for packaging and trust.
