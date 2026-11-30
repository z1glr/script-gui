<script setup lang="ts">
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";

const shown = defineModel<boolean>({ required: true });
</script>

<template>
  <Dialog v-model:open="shown">
    <DialogContent>
      <DialogHeader>
        <DialogTitle>Script GUI</DialogTitle>
        <DialogDescription>
          Script GUI is licensed under the
          <a href="https://www.gnu.org/licenses/gpl-3.0.en.html">GPLv3</a> and
          hosted at <a href="https://github.com/z1glr/script-gui"> GitHub</a>.
        </DialogDescription>
      </DialogHeader>
    </DialogContent>
  </Dialog>
</template>
