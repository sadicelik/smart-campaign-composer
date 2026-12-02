<script setup>
// The details drawer's body: what a campaign targets, says and sends as.
import { computed, ref } from 'vue'
import UiSegmented from './ui/UiSegmented.vue'
import { formatIstanbul } from '../lib/time.js'
import { variesLabel } from '../lib/sms.js'
import { LANG_NAME } from '../lib/campaign.js'

const props = defineProps({ c: { type: Object, required: true } })
const langs = computed(() => Object.keys(props.c.content ?? {}))
const lang = ref(langs.value.includes('tr') ? 'tr' : langs.value[0])
const copy = computed(() => props.c.content?.[lang.value])
const n = (x) => (x ?? 0).toLocaleString('en-US')
</script>

<template>
  <div style="display: contents" data-test="detail">
    <section><h3 class="sec-t">Brief</h3><p class="quote">{{ c.brief }}</p></section>
    <section>
      <h3 class="sec-t">Audience rule</h3>
      <div class="chips"><span v-for="(d, i) in c.description" :key="i" class="chip">{{ d }}</span></div>
    </section>
    <section v-if="c.counts">
      <h3 class="sec-t">Reach</h3>
      <p class="num"><b>{{ n(c.counts.total) }}</b> people · SMS {{ n(c.counts.sms) }} · Email {{ n(c.counts.email) }}</p>
    </section>
    <section v-if="copy">
      <div style="display: flex; align-items: center; gap: 8px; margin-bottom: 8px">
        <h3 class="sec-t" style="margin: 0">Copy</h3>
        <span v-if="langs.length > 1" style="margin-left: auto">
          <UiSegmented v-model="lang" label="Copy language" :options="langs.map((l) => ({ value: l, label: LANG_NAME[l] ?? l }))" />
        </span>
      </div>
      <div style="display: flex; flex-direction: column; gap: 8px">
        <div v-if="copy.sms?.body" class="mini-msg"><b>SMS</b> · {{ copy.sms.body }}</div>
        <div v-if="copy.email?.subject" class="mini-msg"><b>{{ copy.email.subject }}</b></div>
      </div>
    </section>
    <dl class="dl">
      <dt>Sends as</dt>
      <dd>{{ c.sender ? `${c.sender.sms_sender} · ${c.sender.email_from_name} <${c.sender.email_from_address}>` : 'Set at approval' }}</dd>
      <dt>Schedule</dt>
      <dd>{{ c.send_at ? formatIstanbul(c.send_at) + ' (Istanbul)' : c.approved_at ? 'Sent on approval' : 'Not approved yet' }}</dd>
      <dt>A/B test</dt>
      <dd>{{ c.content_b ? variesLabel([c.content_b.varies].flat()) : 'None' }}</dd>
    </dl>
  </div>
</template>
