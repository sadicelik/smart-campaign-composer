<script setup>
// What the customer receives, filled in for a sample person: the SMS on a device, or the email in an mailbox.
// The composer puts each next to the editor it previews and passes already-rendered copy, so it
// follows whichever language and A/B side is on screen.
defineProps({
  part: { type: String, required: true }, // 'sms' | 'email'
  sms: { type: String, default: '' },
  subject: { type: String, default: '' },
  body: { type: String, default: '' },
  parts: { type: Number, default: 1 }, // billed SMS parts, worst case (longest real name and city)
  person: { type: Object, required: true }, // { first_name, city }
  placeholder: Boolean, // no drafts yet
})
</script>

<template>
  <figure v-if="part === 'sms'" class="device-wrap" :class="{ placeholder }" data-test="rendered-sms">
    <div class="device">
      <div class="screen">
        <p class="sender"><span class="avatar" aria-hidden="true">Y</span>Your store</p>
        <p v-if="placeholder" class="msg wait">Drafts appear here</p>
        <p v-else class="msg">{{ sms }}</p>
      </div>
    </div>
    <figcaption>SMS · {{ parts > 1 ? `up to ${parts} parts` : '1 part' }}</figcaption>
  </figure>
  <figure v-else class="mailbox" :class="{ placeholder }" data-test="rendered-email">
    <div class="mail-top">
      <span class="avatar" aria-hidden="true">Y</span>
      <span><b>Your store</b><span class="to">to {{ person.first_name }}</span></span>
    </div>
    <p v-if="placeholder" class="wait">Drafts appear here</p>
    <template v-else>
      <p class="subject">{{ subject }}</p>
      <p class="body">{{ body }}</p>
    </template>
  </figure>
</template>

<style scoped>
/* A light phone outline holding the SMS thread, and a mail window on the sunken tone. Tokens only, so dark follows. */
figure { margin: 0; }
p { margin: 0; }
.avatar { flex: none; display: inline-grid; place-items: center; width: 28px; height: 28px; border-radius: 50%; background: var(--accent-weak); color: var(--accent-ink); font-size: 12px; font-weight: 600; }
.device-wrap { display: grid; gap: 8px; justify-items: center; }
.device-wrap figcaption { color: var(--text-3); font: 12px var(--mono); }
.device { width: 100%; max-width: 200px; min-height: 360px; display: flex; flex-direction: column; background: var(--surface); border: 5px solid var(--line-2); border-radius: 30px; padding: 8px 10px 10px; }
.device::before, .device::after { content: ''; flex: none; align-self: center; width: 44px; height: 4px; border-radius: 2px; background: var(--line-2); }
.device::after { margin-top: auto; width: 64px; }
.screen { display: flex; flex-direction: column; gap: 14px; padding: 12px 0 16px; }
.sender { display: flex; flex-direction: column; align-items: center; gap: 4px; color: var(--text); font-size: 13px; font-weight: 600; padding-bottom: 10px; border-bottom: 1px solid var(--line); }
.msg { align-self: flex-start; max-width: 92%; background: var(--accent-weak); color: var(--text); padding: 9px 11px; border-radius: 14px 14px 14px 4px; font-size: 12.5px; line-height: 1.45; white-space: pre-wrap; overflow-wrap: anywhere; }
.mailbox { background: var(--sunken); border-radius: var(--r2); padding: 14px 16px; display: grid; gap: 8px; align-content: start; }
.mail-top { display: flex; gap: 10px; align-items: center; font-size: 13px; padding-bottom: 10px; border-bottom: 1px solid var(--line); }
.mail-top b { display: block; font-weight: 600; }
.to { display: block; color: var(--text-3); font-size: 12px; }
.subject { font-size: 15px; font-weight: 600; line-height: 1.35; text-wrap: pretty; }
.body { white-space: pre-wrap; font-size: 13.5px; line-height: 1.55; max-height: 280px; overflow: auto; color: var(--text-2); }
.wait { color: var(--text-3); font-size: 13px; }
.placeholder .msg.wait { background: transparent; border: 1px dashed var(--line-2); color: var(--text-3); }
</style>
