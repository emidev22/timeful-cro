<template>
  <span>
    <div
      class="tw-mx-auto tw-mb-24 tw-mt-4 tw-max-w-6xl tw-space-y-4 sm:tw-mb-12 sm:tw-mt-7"
    >
      <!-- Preload images -->
      <div class="tw-hidden">
        <img src="@/assets/doodles/boba/0.jpg" alt="preload" />
        <img src="@/assets/doodles/boba/1.jpg" alt="preload" />
        <img src="@/assets/doodles/boba/2.jpg" alt="preload" />
        <img src="@/assets/doodles/boba/3.jpg" alt="preload" />
        <img src="@/assets/doodles/boba/4.jpg" alt="preload" />
        <img src="@/assets/doodles/boba/5.jpg" alt="preload" />
        <img src="@/assets/doodles/boba/6.jpg" alt="preload" />
        <img src="@/assets/doodles/boba/7.jpg" alt="preload" />
      </div>
      <div
        v-if="loading && !eventsNotEmpty"
        class="tw-flex tw-h-[calc(100vh-10rem)] tw-w-full tw-items-center tw-justify-center"
      >
        <v-progress-circular
          indeterminate
          color="primary"
          :size="20"
          :width="2"
        ></v-progress-circular>
      </div>

      <v-fade-transition>
        <Dashboard v-if="!loading || eventsNotEmpty" />
      </v-fade-transition>

      <div
        class="tw-rounded-md tw-px-6 tw-py-4 sm:tw-mx-4 sm:tw-bg-[#f3f3f366]"
        v-if="!loading || eventsNotEmpty"
      >
        <div
          class="tw-mb-3 tw-text-xl tw-font-medium tw-text-dark-green sm:tw-text-2xl"
        >
          Tools
        </div>
        <div class="tw-flex tw-flex-row tw-items-center tw-gap-2">
          <div
            @click="convertW2M"
            class="tw-cursor-pointer tw-text-sm tw-font-normal tw-text-dark-gray tw-underline"
          >
            Convert When2meet to Timeful
          </div>
          <div
            @click="importTimeful"
            class="tw-cursor-pointer tw-text-sm tw-font-normal tw-text-dark-gray tw-underline"
          >
            Import Timeful Event
          </div>
        </div>
      </div>

      <v-fade-transition>
        <v-card v-if="!loading || eventsNotEmpty" class="tw-mx-4 tw-rounded-lg tw-p-4" elevation="1">
          <div class="tw-mb-3 tw-flex tw-items-center tw-justify-between">
            <div class="tw-text-xl tw-font-medium tw-text-dark-green">Active cycles</div>
            <v-btn small color="primary" :loading="creatingCycle" @click="showCreateCycle = true">Create cycle</v-btn>
          </div>
          <v-alert v-if="cycleError" dense type="error" class="tw-mb-3">{{ cycleError }}</v-alert>
          <v-progress-linear v-if="loadingCycles" indeterminate color="primary" class="tw-mb-3" />
          <div v-if="!loadingCycles && activeCycles.length" class="tw-grid tw-grid-cols-1 tw-gap-3 sm:tw-grid-cols-2 lg:tw-grid-cols-3">
            <router-link v-for="cycle in activeCycles" :key="cycle._id" :to="`/cycles/${cycle.externalId}`" class="tw-rounded-lg tw-border tw-border-light-gray-stroke tw-p-4 tw-no-underline tw-text-black hover:tw-bg-light-gray">
              <div class="tw-font-medium">{{ cycle.name }}</div>
              <div class="tw-mt-1 tw-text-sm tw-text-dark-gray">{{ missionCounts[cycle.externalId] || 0 }} active missions</div>
            </router-link>
          </div>
          <div v-else-if="!loadingCycles" class="tw-rounded-lg tw-bg-light-gray tw-p-6 tw-text-center tw-text-sm tw-text-dark-gray">
            No active cycles.
            <v-btn text small color="primary" @click="showCreateCycle = true">Create one</v-btn>
          </div>
        </v-card>
      </v-fade-transition>

      <v-dialog v-model="showCreateCycle" max-width="480">
        <v-card class="tw-p-4">
          <v-card-title>Create cycle</v-card-title>
          <v-card-text>
            <v-text-field v-model="cycleName" label="Cycle name" outlined dense :error-messages="cycleNameError" @input="cycleNameError = ''" />
            <v-textarea v-model="cycleDescription" label="Description (optional)" outlined dense rows="3" />
            <TimezoneSelector v-model="cycleTimezone" label="Timezone" outlined dense class="tw-mt-4" />
            <div class="tw-mt-4 tw-mb-2 tw-text-xs tw-text-dark-gray">Drag to select multiple dates</div>
            <DatePicker v-model="cycleDates" />
            <v-alert v-if="cycleError" dense type="error" class="tw-mt-3">{{ cycleError }}</v-alert>
          </v-card-text>
          <v-card-actions>
            <v-spacer />
            <v-btn text :disabled="creatingCycle" @click="closeCreateCycle">Cancel</v-btn>
            <v-btn color="primary" :loading="creatingCycle" :disabled="!cycleName.trim() || cycleDates.length === 0" @click="createCycle">Create</v-btn>
          </v-card-actions>
        </v-card>
      </v-dialog>

      <div class="tw-flex tw-flex-col tw-items-center tw-justify-between">
        <router-link
          class="tw-text-xs tw-font-medium tw-text-gray"
          :to="{ name: 'privacy-policy' }"
        >
          Privacy Policy
        </router-link>
      </div>

      <!-- FAB -->
      <BottomFab
        v-if="isPhone"
        id="create-event-btn"
        @click="() => _createNew()"
      >
        <v-icon>mdi-plus</v-icon>
      </BottomFab>

      <!-- When2meet Import Dialog -->
      <When2meetImportDialog v-model="showW2MDialog" />

      <!-- Timeful Import Dialog -->
      <TimefulImportDialog v-model="showImportDialog" />
    </div>
  </span>
</template>

<script>
import EventType from "@/components/EventType.vue"
import BottomFab from "@/components/BottomFab.vue"
import CreateSpeedDial from "@/components/CreateSpeedDial.vue"
import When2meetImportDialog from "@/components/When2meetImportDialog.vue"
import TimefulImportDialog from "@/components/TimefulImportDialog.vue"
import Dashboard from "@/components/home/Dashboard.vue"
import DatePicker from "@/components/DatePicker.vue"
import TimezoneSelector from "@/components/schedule_overlap/TimezoneSelector.vue"
import { mapState, mapActions, mapMutations } from "vuex"
import { eventTypes } from "@/constants"
import { isPhone, get, post } from "@/utils"
import dayjs from "dayjs"
import utc from "dayjs/plugin/utc"
import timezone from "dayjs/plugin/timezone"

dayjs.extend(utc)
dayjs.extend(timezone)

export default {
  name: "Home",

  metaInfo: {
    title: "Home - Timeful",
  },

  components: {
    EventType,
    BottomFab,
    CreateSpeedDial,
    When2meetImportDialog,
    TimefulImportDialog,
    Dashboard,
    DatePicker,
    TimezoneSelector,
  },

  props: {
    contactsPayload: {
      type: Object,
      default: () => ({}),
    },
    openNewGroup: { type: Boolean, default: false },
  },

  data: () => ({
    loading: true,
    showW2MDialog: false,
    showImportDialog: false,
    showCreateCycle: false,
    creatingCycle: false,
    cycleName: "",
    cycleDescription: "",
    cycleNameError: "",
    cycleError: "",
    cycleDates: [],
    cycleTimezone: (() => {
      try {
        return JSON.parse(localStorage.getItem("timezone")) || {
          value: "UTC",
          label: "UTC",
          gmtString: "(GMT+0:00)",
        }
      } catch (_) {
        return { value: "UTC", label: "UTC", gmtString: "(GMT+0:00)" }
      }
    })(),
  }),

  mounted() {
    // If coming from enabling contacts, show the dialog. Checks if contactsPayload is not an Observer.
    this.setNewDialogOptions({
      show: Object.keys(this.contactsPayload).length > 0 || this.openNewGroup,
      contactsPayload: this.contactsPayload,
      openNewGroup: this.openNewGroup,
      eventOnly: false,
    })
  },

  computed: {
    ...mapState(["events", "authUser", "groupsEnabled", "activeCycles", "missionCounts", "cyclesLoading"]),
    eventsNotEmpty() {
      return this.events.length > 0
    },
    isPhone() {
      return isPhone(this.$vuetify)
    },
    loadingCycles() {
      return this.cyclesLoading || this.creatingCycle
    },
  },

  methods: {
    ...mapMutations(["setAuthUser", "setNewDialogOptions"]),
    ...mapActions(["getEvents", "createNew", "createCycle"]),
    userRespondedToEvent(event) {
      return event.hasResponded ?? false
    },
    _createNew() {
      this.createNew({ eventOnly: false })
    },
    createFolder() {},
    convertW2M() {
      this.showW2MDialog = true
      this.$posthog?.capture("convert_when2meet_to_timeful_clicked")
    },
    importTimeful() {
      this.showImportDialog = true
      this.$posthog?.capture("import_timeful_event_clicked")
    },
    createCycle() {
      this.cycleError = ""
      this.cycleNameError = ""
      if (!this.cycleName.trim()) {
        this.cycleNameError = "Cycle name is required."
        return
      }
      if (this.cycleDates.length === 0) {
        this.cycleError = "Select at least one date for the cycle."
        return
      }
      const timezoneValue = this.cycleTimezone?.value || "UTC"
      const dates = this.cycleDates
        .slice()
        .sort()
        .map((date) => dayjs.tz(`${date} 07:00`, timezoneValue).toISOString())
      this.creatingCycle = true
      this.$store
        .dispatch("createCycle", {
          name: this.cycleName,
          description: this.cycleDescription,
          dates,
          duration: 5,
          timezone: timezoneValue,
        })
        .then(() => {
          this.showCreateCycle = false
          this.cycleName = ""
          this.cycleDescription = ""
          this.cycleDates = []
          this.cycleError = ""
          this.cycleNameError = ""
          this.$posthog?.capture("create_cycle_success")
        })
        .catch((error) => {
          this.cycleError = error.message || "Failed to create cycle."
          this.$posthog?.capture("create_cycle_failure", { error: this.cycleError })
        })
        .finally(() => {
          this.creatingCycle = false
        })
    },
    closeCreateCycle() {
      if (this.creatingCycle) return
      this.showCreateCycle = false
      this.cycleName = ""
      this.cycleDescription = ""
      this.cycleDates = []
      this.cycleError = ""
      this.cycleNameError = ""
    },
  },

  created() {
    this.getEvents().then(() => {
      this.loading = false
    })
    get("/user/profile")
      .then((authUser) => {
        this.setAuthUser(authUser)
      })
      .catch(() => {
        this.setAuthUser(null)
      })
    this.$store.dispatch("loadActiveCycles").catch(() => {
      this.cycleError = "Unable to load active cycles."
    })
  },
}
</script>

<style>
@keyframes boba {
  0% {
    background-image: url("@/assets/doodles/boba/0.jpg");
  }
  12.5% {
    background-image: url("@/assets/doodles/boba/1.jpg");
  }
  25% {
    background-image: url("@/assets/doodles/boba/2.jpg");
  }
  37.5% {
    background-image: url("@/assets/doodles/boba/3.jpg");
  }
  50% {
    background-image: url("@/assets/doodles/boba/4.jpg");
  }
  62.5% {
    background-image: url("@/assets/doodles/boba/5.jpg");
  }
  75% {
    background-image: url("@/assets/doodles/boba/6.jpg");
  }
  87.5% {
    background-image: url("@/assets/doodles/boba/7.jpg");
  }
  100% {
    background-image: url("@/assets/doodles/boba/0.jpg");
  }
}

.animate-boba {
  animation: boba 1.04s steps(1) infinite;
  animation-play-state: paused;
  transition: animation-play-state 0s 1.04s;
}

.animate-boba:hover {
  animation-play-state: running;
  transition: animation-play-state 0s;
}
</style>
