<script setup>
// Messages/sec per channel over the last 60 seconds, against the 100/s cap. Inline SVG: no chart library.
import { computed } from 'vue'

const props = defineProps({ points: Array }) // [{ t, sms_rps, email_rps }]
const W = 600, H = 160, CAP = 100, TOP = 120
const y = (v) => H - (Math.min(v, TOP) / TOP) * H
const line = (key) => {
  const pts = props.points.slice(-60)
  return pts.map((p, i) => `${(i / 59) * W},${y(p[key])}`).join(' ')
}
const last = computed(() => props.points.at(-1) ?? { sms_rps: 0, email_rps: 0 })
</script>

<template>
  <figure class="chart">
    <figcaption>
      Messages per second · <span class="sms">SMS {{ last.sms_rps }}</span> · <span class="email">email {{ last.email_rps }}</span>
      · limit 100 per channel
    </figcaption>
    <svg :viewBox="`0 0 ${W} ${H}`" role="img"
      :aria-label="`Throughput: SMS ${last.sms_rps} per second, email ${last.email_rps} per second, limit 100`">
      <line x1="0" :y1="y(CAP)" :x2="W" :y2="y(CAP)" class="cap" />
      <text x="4" :y="y(CAP) - 4" class="cap-label">100/s</text>
      <polyline :points="line('email_rps')" class="email" />
      <polyline :points="line('sms_rps')" class="sms" />
    </svg>
  </figure>
</template>

<style scoped>
.chart { margin: 0; display: grid; gap: 6px; }
figcaption { color: var(--muted); font-size: 14px; }
svg { width: 100%; height: 160px; background: #fff; border: 1px solid var(--line); border-radius: 6px; }
polyline { fill: none; stroke-width: 2; vector-effect: non-scaling-stroke; }
polyline.sms, span.sms { stroke: var(--ink); color: var(--ink); }
polyline.email, span.email { stroke: var(--ok); color: var(--ok); }
.cap { stroke: var(--error); stroke-dasharray: 6 4; vector-effect: non-scaling-stroke; }
.cap-label { fill: var(--error); font-size: 11px; }
</style>
