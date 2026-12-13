<script setup lang="ts">
import SiteNav from './components/SiteNav.vue'
import HeroSection from './components/HeroSection.vue'
import FeatureBento from './components/FeatureBento.vue'
import InterfaceSection from './components/InterfaceSection.vue'
import HowItWorks from './components/HowItWorks.vue'
import FormatsSection from './components/FormatsSection.vue'
import StackSection from './components/StackSection.vue'
import DownloadSection from './components/DownloadSection.vue'
import SiteFooter from './components/SiteFooter.vue'
</script>

<template>
  <div class="relative min-h-screen bg-base">
    <SiteNav />
    <main>
      <HeroSection />
      <FeatureBento />
      <InterfaceSection />
      <HowItWorks />
      <FormatsSection />
      <StackSection />
      <DownloadSection />
    </main>
    <SiteFooter />
  </div>
</template>
