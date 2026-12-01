<script setup lang="ts">
import licensesJson from "@/licenses.json";
import { Browser } from "@wailsio/runtime";
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";

const shown = defineModel<boolean>({ required: true });

const licensesSorted = Object.entries(licensesJson)
  .map(([key, value]) => ({ name: key, ...value }))
  .sort((a, b) => a.name.localeCompare(b.name));
</script>

<template>
  <Dialog v-model:open="shown">
    <DialogContent class="max-h-5/6 flex flex-col">
      <DialogHeader>
        <DialogTitle>Licenses</DialogTitle>
      </DialogHeader>
      <DialogDescription
        >Script GUI uses the following opensource projects</DialogDescription
      >
      <div class="overflow-y-auto overflow-x-clip h-fit">
        <Accordion
          type="multiple"
          collapsible
          class="w-full"
          default-value="item-1"
        >
          <AccordionItem
            v-for="license in licensesSorted"
            :key="license.name"
            :value="license.name"
          >
            <AccordionTrigger>
              {{ license.name }}
            </AccordionTrigger>
            <AccordionContent>
              <a
                :href="license.url"
                @click.prevent="Browser.OpenURL(license.url)"
                >{{ license.url }}</a
              >

              <div class="whitespace-pre mt-2">
                {{ license.license.trim() }}
              </div>
            </AccordionContent>
          </AccordionItem>
        </Accordion>
      </div>
    </DialogContent>
  </Dialog>
</template>
