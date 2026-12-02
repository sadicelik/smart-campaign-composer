// Small shared state the shell shows: workspace name and the sidebar counts.
import { reactive } from 'vue'

function readCollapsed() {
  try {
    return localStorage.getItem('scc-sidebar') === 'collapsed'
  } catch {
    return false
  }
}

export const workspace = reactive({ name: '', campaigns: 0, segments: 0, templates: 0, collapsed: readCollapsed() })

export function toggleSidebar() {
  workspace.collapsed = !workspace.collapsed
  try {
    localStorage.setItem('scc-sidebar', workspace.collapsed ? 'collapsed' : 'open')
  } catch {
    /* not remembered */
  }
}
