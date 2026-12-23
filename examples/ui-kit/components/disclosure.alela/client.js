const open = alela.signal('open', false);
alela.action('toggle', () => open.value = !open.value);
