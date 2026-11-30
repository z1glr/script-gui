<script setup lang="ts">
import {
  Menubar,
  MenubarContent,
  MenubarItem,
  MenubarMenu,
  MenubarSeparator,
  MenubarTrigger,
} from "@/components/ui/menubar";

import { onMounted, ref } from "vue";
import {
  QuitProgram,
  SaveExportTemplate,
  Welcome,
} from "bindings/github.com/z1glr/script_gui/backend";
import {
  calculate,
  openFile,
  openInput as loadInput,
  reload,
  saveInput,
  saveInputAs,
  exportResults,
} from "@/lib/backendFunctions";
import { useProgramStore } from "@/stores/program";
import ThemeSwitcher from "@/components/MenuBar/ThemeSwitcher.vue";
import {
  Certificate,
  X,
  Info,
  Calculator,
  RotateCcw,
  FolderOpen,
  Settings as SettingsIcon,
  Save,
  FileText,
} from "@lucide/vue";
import { SaveBraces } from "@/components/icons/save-braces";
import { OpenBraces } from "@/components/icons/open-braces";
import { Kbd } from "@/components/ui/kbd";
import About from "@/components/MenuBar/About.vue";
import Licenses from "@/components/MenuBar/Licenses.vue";
import Settings from "@/components/MenuBar/Settings.vue";
import { toast } from "vue-sonner";

const program = useProgramStore();
const showLicenses = ref(false);
const showAbout = ref(false);
const showSettings = ref(false);

onMounted(async () => {
  program.welcome = await Welcome();

  if (!program.welcome.StaticProgram) {
    await openFile();
  } else {
    await reload();
  }
});

async function saveExportTemplate() {
  try {
    await SaveExportTemplate();
    toast.success("Export template saved");
  } catch {
    toast.error("Saving export template failed");
  }
}
</script>

<template>
  <div class="flex w-full shrink-0 gap-2">
    <Menubar class="flex-1">
      <MenubarMenu>
        <MenubarTrigger>File</MenubarTrigger>
        <MenubarContent>
          <template v-if="!program.welcome.StaticProgram">
            <MenubarItem @click="openFile">
              <FolderOpen />
              Open
              <Kbd class="ml-auto">ctrl+shift+o</Kbd>
            </MenubarItem>
            <MenubarSeparator />
          </template>
          <MenubarItem @click="loadInput()">
            <OpenBraces />
            Load
            <Kbd class="ml-auto"> ctrl+o </Kbd>
          </MenubarItem>
          <MenubarItem @click="saveInput">
            <SaveBraces />
            Save
            <Kbd class="ml-auto">ctrl+s</Kbd>
          </MenubarItem>
          <MenubarItem @click="saveInputAs">
            <SaveBraces />
            Save as
            <Kbd class="ml-auto">ctrl+Shift+s</Kbd>
          </MenubarItem>
          <MenubarSeparator />
          <MenubarItem @click="showSettings = true">
            <SettingsIcon />
            Settings
          </MenubarItem>
          <MenubarSeparator />
          <MenubarItem @click="QuitProgram">
            <X />
            Quit
            <Kbd class="ml-auto">ctrl+q</Kbd>
          </MenubarItem>
        </MenubarContent>
      </MenubarMenu>
      <MenubarMenu>
        <MenubarTrigger>Program</MenubarTrigger>
        <MenubarContent>
          <MenubarItem @click="calculate">
            <Calculator />
            Calculate<Kbd class="ml-auto">F5</Kbd></MenubarItem
          >
          <MenubarItem @click="reload" v-if="!program.welcome.StaticProgram">
            <RotateCcw />
            Reload
            <Kbd class="ml-auto">ctrl+r</Kbd>
          </MenubarItem>
          <MenubarSeparator />
          <MenubarItem @click="exportResults">
            <FileText />
            Export Results
            <Kbd class="ml-auto">ctrl+e</Kbd>
          </MenubarItem>
        </MenubarContent>
      </MenubarMenu>
      <MenubarMenu>
        <MenubarTrigger>About</MenubarTrigger>
        <MenubarContent>
          <MenubarItem @click="saveExportTemplate">
            <Save />
            Save export template
          </MenubarItem>
          <MenubarSeparator />
          <MenubarItem @click="() => (showLicenses = true)">
            <Certificate />
            Licenses
          </MenubarItem>
          <MenubarItem @click="() => (showAbout = true)">
            <Info />
            About Script GUI
          </MenubarItem>
        </MenubarContent>
      </MenubarMenu>
    </Menubar>

    <ThemeSwitcher />

    <Settings v-model="showSettings" />
    <About v-model="showAbout" />
    <Licenses v-model="showLicenses" />
  </div>
</template>
