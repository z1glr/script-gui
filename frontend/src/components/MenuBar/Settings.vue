<script setup lang="ts">
import { ButtonGroup } from "../ui/button-group";
import { Button } from "../ui/button";
import AlertDialog from "../ui/alert-dialog/AlertDialog.vue";
import AlertDialogContent from "../ui/alert-dialog/AlertDialogContent.vue";
import AlertDialogHeader from "../ui/alert-dialog/AlertDialogHeader.vue";
import AlertDialogTitle from "../ui/alert-dialog/AlertDialogTitle.vue";
import AlertDialogFooter from "../ui/alert-dialog/AlertDialogFooter.vue";
import { ref, watch } from "vue";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from "@/components/ui/input-group";
import { FolderOpen, RotateCcw } from "@lucide/vue";
import {
  GetSettings,
  SaveSettings,
  SelectExportTemplate,
} from "bindings/github.com/z1glr/script_gui/backend";
import { FrontendSettings } from "bindings/github.com/z1glr/script_gui/pkg/config";
import { toast } from "vue-sonner";

const showSettings = defineModel<boolean>();
const settings = ref<FrontendSettings>();

watch(showSettings, async (showSettings) => {
  if (showSettings) {
    settings.value = await GetSettings();
  }
});

async function selectExportTemplate() {
  const res = await SelectExportTemplate();

  if (res !== null && settings.value !== undefined) {
    settings.value.export_template = res;
  }
}

async function save() {
  if (settings.value !== undefined) {
    try {
      await SaveSettings(settings.value);
      toast.success("Settings saved");
    } catch {
      toast.error("Saving settings failed");
    }

    showSettings.value = false;
  }
}

function discard() {
  showSettings.value = false;
}
</script>

<template>
  <AlertDialog v-model:open="showSettings">
    <AlertDialogContent :show-close-button="false">
      <AlertDialogHeader>
        <AlertDialogTitle>Settings</AlertDialogTitle>
      </AlertDialogHeader>
      <div
        v-if="settings !== undefined"
        class="grid grid-cols-[auto_1fr] gap-2 items-baseline"
      >
        <div>Export template</div>
        <InputGroup>
          <InputGroupInput
            v-model="settings.export_template"
            placeholder="Leave blank for integrated template"
          />
          <InputGroupAddon>
            <InputGroupButton @click="selectExportTemplate">
              <FolderOpen />
            </InputGroupButton>
          </InputGroupAddon>

          <InputGroupAddon align="inline-end">
            <InputGroupButton
              @click="
                () => (!!settings ? (settings.export_template = '') : undefined)
              "
            >
              <RotateCcw />
            </InputGroupButton>
          </InputGroupAddon>
        </InputGroup>
      </div>

      <AlertDialogFooter>
        <ButtonGroup>
          <Button variant="destructive" @click="discard">Cancel</Button>
          <Button variant="outline" @click="save">Save</Button>
        </ButtonGroup>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
