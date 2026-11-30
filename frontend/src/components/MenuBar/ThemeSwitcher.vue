<script setup lang="ts">
import { useColorMode } from "@vueuse/core";
import { Moon, Sun, SunMoon } from "@lucide/vue";

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";

import { Design } from "bindings/github.com/z1glr/script_gui/pkg/config";
import { ref, watch } from "vue";
import {
  GetDesign,
  SetDesign,
} from "bindings/github.com/z1glr/script_gui/backend";

const displayMode = useColorMode();
const mode = ref<Design>();

void (async () => {
  const res = await GetDesign();

  if (!!res) {
    displayMode.value = res;
  }
})();

watch(mode, async (mode) => {
  if (!!mode) {
    const res = await SetDesign(mode);

    if (!!res) {
      displayMode.value = res;
    }
  }
});
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
      <Button variant="outline">
        <Sun class="scale-100 dark:scale-0" />
        <Moon class="absolute scale-0 dark:scale-100" />
        <span class="sr-only">Toggle theme</span>
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end">
      <DropdownMenuItem @click="mode = Design.DesignAuto">
        <SunMoon />System
      </DropdownMenuItem>
      <DropdownMenuItem @click="mode = Design.DesignLight">
        <Sun />Light
      </DropdownMenuItem>
      <DropdownMenuItem @click="mode = Design.DesignDark">
        <Moon />Dark
      </DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
