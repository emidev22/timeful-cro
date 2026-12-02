<template>
  <footer
    class="tw-shrink-0 tw-bg-[#07392b] tw-px-6 tw-py-10 tw-text-center tw-text-white"
  >
    <p class="tw-mb-3 tw-text-xl tw-font-bold sm:tw-text-2xl">
      Cyclotron is forked from
      <a href="https://timeful.app/" class="footer-link">Timeful</a>.
    </p>
    <p class="tw-mb-0 tw-text-sm">
      Original Timeful project &copy; Liu Laboratories LLC.
      <a href="https://github.com/emidev22/cyclotron" class="footer-link">
        Cyclotron source code
      </a>
      is available under the GNU AGPL v3.
      <router-link :to="{ name: 'privacy-policy' }" class="footer-link">
        Upstream privacy policy
      </router-link>
    </p>
  </footer>
</template>

<script>
export default {
  name: "Footer",
}
</script>

<style scoped>
.footer-link {
  color: #99f6c5;
  text-decoration: underline;
  text-underline-offset: 0.15em;
}
</style>
