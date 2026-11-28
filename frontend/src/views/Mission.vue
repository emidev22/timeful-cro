<template>
  <div class="tw-mx-auto tw-max-w-6xl tw-p-4">
    <v-alert v-if="error" type="error" dense>{{ error }}</v-alert>
    <template v-if="mission">
      <div class="tw-mb-4"><router-link :to="`/cycles/${mission.cycleExternalId}`" class="tw-text-sm tw-text-primary">Back to cycle</router-link><h1 class="tw-text-2xl tw-font-bold">{{ mission.name }}</h1></div>
      <v-card class="tw-mb-4 tw-p-4"><div class="tw-flex tw-flex-wrap tw-gap-2"><v-chip small color="primary" text-color="white">Mission participants: {{ mission.participantDiscordIds?.length || 0 }}</v-chip><v-chip v-if="mission.assignedGmDiscordId" small color="green" text-color="white">Assigned GM: {{ mission.assignedGmName || "Name unavailable" }}</v-chip><v-chip v-else small>GM unassigned</v-chip></div></v-card>
      <v-card class="tw-p-4">
        <iframe v-if="cycleEventUrl" :src="cycleEventUrl" title="Mission shared availability" class="tw-h-[75vh] tw-w-full tw-border-0" />
        <p class="tw-mt-3 tw-text-xs tw-text-dark-gray">Mission pages edit the same cycle availability. Green means the assigned GM is available; yellow means unavailable; neutral means no GM is assigned or determinable.</p>
      </v-card>
    </template>
  </div>
</template>
<script>
import { get } from "@/utils"
export default {
  name: "Mission", data: () => ({ mission: null, cycleEventUrl: "", error: "" }),
  async created() {
    try {
      this.mission = await get(`/browser/v1/missions/${this.$route.params.missionId}`)
      const cycle = await get(`/browser/v1/cycles/${this.mission.cycleExternalId}`)
      this.cycleEventUrl = `/e/${cycle.eventId}`
    } catch (e) { this.error = e?.parsed?.error || "Unable to load mission" }
  }
}
</script>
