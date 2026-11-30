<script setup lang="ts">
import { Toaster } from "vue-sonner";
import "vue-sonner/style.css";
import { useColorMode } from "@vueuse/core";
import BlockingSpinner from "./components/ui/BlockingSpinner.vue";
import MainWindow from "@/MainWindow.vue";
import MenuBar from "@/components/MenuBar/MenuBar.vue";
import { hotkeys as shortcuts } from "@/lib/shortcuts";

const mode = useColorMode();

shortcuts();
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-2">
    <MenuBar />
    <MainWindow />
  </div>
  <BlockingSpinner />
  <Toaster :theme="mode as 'light' | 'dark'" richColors />
</template>
