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
/* Device surfaces, not cards: a device with the SMS thread, and a mail window on the sunken tone. */
figure { margin: 0; }
p { margin: 0; }
.avatar { flex: none; display: inline-grid; place-items: center; width: 28px; height: 28px; border-radius: 50%; background: var(--accent-weak); color: var(--accent-ink); font-size: 12px; font-weight: 600; }
.device-wrap { display: grid; gap: 6px; justify-items: center; }
.device-wrap figcaption { color: var(--text-3); font: 12px var(--mono); }
.device { width: 100%; max-width: 250px; background: #1E1C19; border-radius: 28px; padding: 7px; box-shadow: var(--sh1); }
.screen { background: #F3F1ED; border-radius: 22px; min-height: 168px; padding: 12px 10px 16px; display: flex; flex-direction: column; gap: 10px; }
:root[data-theme=dark] .screen { background: #2A2825; }
.sender { display: flex; flex-direction: column; align-items: center; gap: 3px; color: var(--text-3); font-size: 11px; padding-bottom: 8px; border-bottom: 1px solid rgb(0 0 0 / .06); }
.msg { align-self: flex-start; max-width: 90%; background: #fff; color: #1E1C19; padding: 8px 11px; border-radius: 16px 16px 16px 4px; font-size: 13px; line-height: 1.4; white-space: pre-wrap; overflow-wrap: anywhere; }
:root[data-theme=dark] .msg { background: #33302C; color: var(--text); }
.mailbox { background: var(--sunken); border-radius: var(--r2); padding: 14px 16px; display: grid; gap: 8px; align-content: start; }
.mail-top { display: flex; gap: 10px; align-items: center; font-size: 13px; padding-bottom: 10px; border-bottom: 1px solid var(--line); }
.mail-top b { display: block; font-weight: 600; }
.to { display: block; color: var(--text-3); font-size: 12px; }
.subject { font-size: 15px; font-weight: 600; line-height: 1.35; text-wrap: pretty; }
.body { white-space: pre-wrap; font-size: 13.5px; line-height: 1.55; max-height: 280px; overflow: auto; color: var(--text-2); }
.wait { color: var(--text-3); font-size: 13px; }
.placeholder .msg.wait { background: transparent; border: 1px dashed var(--line-2); color: var(--text-3); }
</style>
