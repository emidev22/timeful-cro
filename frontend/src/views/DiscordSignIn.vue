<template>
  <div class="tw-flex tw-min-h-screen tw-items-center tw-justify-center tw-bg-light-gray tw-px-4">
    <v-card class="tw-w-full tw-max-w-[420px] tw-rounded-xl tw-p-6 tw-text-center">
      <h1 class="tw-mb-2 tw-text-2xl tw-font-medium">Sign in to Cyclotron</h1>
      <p class="tw-mb-6 tw-text-sm tw-text-dark-gray">Authentication uses Discord only.</p>
      <v-alert v-if="error" dense type="error" class="tw-mb-4">{{ error }}</v-alert>
      <v-btn block large color="#5865F2" dark :loading="starting" @click="start">
        <v-icon left>mdi-discord</v-icon> Continue with Discord
      </v-btn>
    </v-card>
  </div>
</template>
<script>
export default {
  name: "DiscordSignIn",
  data: () => ({ starting: false }),
  computed: { error() { const messages = { "discord-authorization-denied": "Discord authorization was denied.", "invalid-oauth-state": "The login request expired or was invalid. Please try again.", "missing-oauth-code": "Discord did not return an authorization code." }; return messages[this.$route.query.error] || (this.$route.query.error ? "Discord sign-in failed. Please try again." : "") } },
  methods: { start() { this.starting = true; window.location.assign("/api/auth/discord/start") } }
}
</script>
