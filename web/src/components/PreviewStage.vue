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
.stage { background: var(--cream-2); border-radius: var(--radius-card); padding: 20px; display: grid; gap: 12px; justify-items: center; }
.person { justify-self: stretch; display: flex; flex-wrap: wrap; align-items: center; gap: 6px; color: var(--muted); font-size: 14px; }
.person input { font: inherit; color: var(--ink); width: 11ch; padding: 4px 10px; border: 0; border-radius: 999px; background: var(--panel); }
.caption { justify-self: start; margin: 0; color: var(--muted); font-size: 13px; }
figure { margin: 0; }
.phone-wrap { display: grid; gap: 6px; justify-items: center; }
.phone-wrap figcaption { color: var(--muted); font: 500 12px var(--mono); }
.phone { width: 248px; background: var(--ink); border-radius: 36px; padding: 10px; }
.screen { background: var(--field); border-radius: 27px; min-height: 150px; padding: 18px 12px; } /* sized to the message, no empty lower half */
.bubble { margin: 0; background: var(--bubble); padding: 10px 12px; border-radius: 18px 18px 18px 4px; font-size: 14px; white-space: pre-wrap; overflow-wrap: anywhere; }
.inbox { justify-self: stretch; background: var(--panel); border-radius: var(--radius-card); padding: 12px 14px; /* flat: only cards are raised */ display: grid; gap: 6px; }
.inbox p { margin: 0; }
.meta { color: var(--muted); font-size: 13px; }
.subject { font: 700 17px/1.3 var(--head); }
.body { white-space: pre-wrap; max-height: 40vh; overflow: auto; }
.placeholder .phone, .placeholder .inbox { opacity: 0.35; }
.placeholder .inbox { min-height: 120px; }
.placeholder .screen { min-height: 200px; }
.empty { margin: 0; color: var(--muted); }
</style>
