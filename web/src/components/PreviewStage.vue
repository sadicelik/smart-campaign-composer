<script setup>
// What the customer receives, filled in for a sample person: an SMS on a phone and an email in an inbox.
// The composer passes already-rendered copy, so this follows whichever language and A/B side is on screen.
defineProps({
  sms: { type: String, default: '' },
  subject: { type: String, default: '' },
  body: { type: String, default: '' },
  channels: { type: Array, default: () => [] },
  parts: { type: Number, default: 1 }, // billed SMS parts, worst case (longest real name and city)
  person: { type: Object, required: true }, // { first_name, city }
  placeholder: Boolean, // no drafts yet
})
const emit = defineEmits(['update:person'])
</script>

<template>
  <section class="stage" :class="{ placeholder }" aria-label="Preview">
    <template v-if="placeholder">
      <div class="phone" aria-hidden="true"><div class="screen" /></div>
      <div class="inbox" aria-hidden="true" />
      <p class="empty">Drafts appear here</p>
    </template>
    <template v-else>
      <div class="person" data-test="sample-person">
        <span>Preview as</span>
        <input :value="person.first_name" aria-label="Sample first name"
          @input="emit('update:person', { ...person, first_name: $event.target.value })" />
        <span>from</span>
        <input :value="person.city" aria-label="Sample city"
          @input="emit('update:person', { ...person, city: $event.target.value })" />
      </div>
      <p class="caption">{{ person.first_name }} from {{ person.city }} receives</p>
      <figure v-if="channels.includes('sms')" class="phone-wrap" data-test="rendered-sms">
        <div class="phone"><div class="screen"><p class="bubble">{{ sms }}</p></div></div>
        <figcaption>SMS · {{ parts > 1 ? `up to ${parts} parts` : '1 part' }}</figcaption>
      </figure>
      <figure v-if="channels.includes('email')" class="inbox" data-test="rendered-email">
        <p class="meta">From: Your store · To: {{ person.first_name }}</p>
        <p class="subject">{{ subject }}</p>
        <p class="body">{{ body }}</p>
      </figure>
    </template>
  </section>
</template>

<style scoped>
/* Follows the design-20 preview: a dark phone with the SMS bubble, then a mail window. */
.stage { display: grid; gap: var(--s3); justify-items: center; }
.person { justify-self: stretch; display: flex; flex-wrap: wrap; align-items: center; gap: 6px; color: var(--text-3); font-size: 13px; }
.person input { font: inherit; color: var(--text); width: 10ch; height: 28px; padding: 0 8px; border: 1px solid var(--line-2); border-radius: var(--r1); background: var(--surface); }
.caption { justify-self: start; margin: 0; color: var(--text-3); font-size: 12.5px; }
figure { margin: 0; }
.phone-wrap { display: grid; gap: 6px; justify-items: center; width: 100%; }
.phone-wrap figcaption { color: var(--text-3); font: 12px var(--mono); }
.phone { width: 100%; max-width: 260px; background: #1E1C19; border-radius: 30px; padding: 9px; box-shadow: var(--sh1); }
.screen { background: #F3F1ED; border-radius: 22px; min-height: 180px; padding: 16px 12px; display: flex; flex-direction: column; justify-content: flex-end; }
:root[data-theme=dark] .screen { background: #2A2825; }
.bubble { margin: 0; align-self: flex-start; max-width: 92%; background: #fff; color: #1E1C19; border: 1px solid #E2DED6; padding: 8px 11px; border-radius: 16px 16px 16px 4px; font-size: 13px; line-height: 1.4; white-space: pre-wrap; overflow-wrap: anywhere; }
:root[data-theme=dark] .bubble { background: #33302C; color: var(--text); border-color: #3D3A35; }
.inbox { justify-self: stretch; background: var(--surface); border: 1px solid var(--line); border-radius: var(--r2); padding: 12px 14px; display: grid; gap: 6px; }
.inbox p { margin: 0; }
.meta { color: var(--text-3); font-size: 12.5px; }
.subject { font-size: 15px; font-weight: 600; line-height: 1.35; }
.body { white-space: pre-wrap; font-size: 13.5px; line-height: 1.55; max-height: 260px; overflow: auto; }
.placeholder .phone, .placeholder .inbox { opacity: 0.4; }
.placeholder .inbox { min-height: 120px; }
.empty { margin: 0; color: var(--text-3); font-size: 13px; }
</style>
