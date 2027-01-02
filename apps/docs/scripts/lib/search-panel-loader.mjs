// A webpack loader for Nextra's search component: its result panel opens and
// closes without the 200ms fade. Nextra 4.6.1 has no setting for it.
//
// Headless UI 2.2.10 leaves a fading panel in the page for good, invisible, when
// the reader picks a result while it still fades in and the browser is slow: it
// waits for the fade-in, finds the fade-out running and does not wait again.
// Without a fade there is nothing to wait for.
const FADING = 'jsx(ComboboxOptions, { transition: true,'

export const SEARCH_COMPONENT = /[\\/]nextra[\\/]dist[\\/]client[\\/]components[\\/]search\.js$/

export default function searchPanelLoader(source) {
  if (source.split(FADING).length !== 2) {
    throw new Error("Nextra's search component changed: check whether its result panel still needs scripts/lib/search-panel-loader.mjs")
  }
  return source.replace(FADING, FADING.replace('true', 'false'))
}
