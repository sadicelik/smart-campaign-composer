// Marketers pick and read times in Istanbul time; the API speaks UTC.

// istanbulToISO turns a datetime-local value ("2026-11-28T14:00") into a UTC instant.
// shortcut: Turkey has used a fixed UTC+3 offset since 2016; switch to a tz library if that changes.
export const istanbulToISO = (local) => new Date(`${local}:00+03:00`).toISOString()

const fmt = new Intl.DateTimeFormat('en-GB', {
  timeZone: 'Europe/Istanbul', day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit', hourCycle: 'h23',
})

// formatIstanbul renders an instant as "28 Nov 14:00".
export const formatIstanbul = (iso) => fmt.format(new Date(iso)).replace(',', '')
