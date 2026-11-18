<template>
  <div class="tw-mx-auto tw-max-w-6xl tw-p-4">
    <v-alert v-if="error" type="error" dense>{{ error }}</v-alert>
    <template v-if="cycle">
      <div class="tw-mb-4 tw-flex tw-items-center tw-justify-between">
        <div><h1 class="tw-text-2xl tw-font-bold">{{ cycle.name }}</h1><div class="tw-text-sm tw-text-dark-gray">Cycle availability</div></div>
        <v-btn text color="primary" :href="`/e/${cycle.eventId}`">Open shared schedule</v-btn>
      </div>
      <v-card class="tw-mb-4 tw-p-4"><h2 class="tw-mb-2 tw-text-lg tw-font-medium">Active missions</h2>
        <v-chip v-for="mission in missions" :key="mission._id" class="tw-mr-2 tw-mb-2" color="primary" text-color="white" :to="`/missions/${mission.externalId}`">{{ mission.name }}</v-chip>
        <div v-if="missions.length === 0" class="tw-text-sm tw-text-dark-gray">No active missions</div>
      </v-card>
      <v-card class="tw-p-4"><iframe v-if="eventUrl" :src="eventUrl" title="Shared cycle schedule" class="tw-h-[75vh] tw-w-full tw-border-0" /></v-card>
    </template>
  </div>
</template>
<script>
import { get } from "@/utils"
export default {
  name: "Cycle", data: () => ({ cycle: null, missions: [], eventUrl: "", error: "" }),
  async created() {
    try {
      this.cycle = await get(`/browser/v1/cycles/${this.$route.params.cycleId}`)
      this.eventUrl = `/e/${this.cycle.eventId}`
      const missionResponse = await get(`/browser/v1/cycles/${this.cycle.externalId}/missions`)
      this.missions = (missionResponse.missions || []).filter((mission) => mission.active)
      // Mission listing is supplied by Kevin and loaded from cycle metadata; active missions appear once synchronized.
    } catch (e) { this.error = e?.parsed?.error || "Unable to load cycle" }
  }
}
</script>
