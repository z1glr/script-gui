<script setup lang="ts">
import { type Component, computed, ref, watch } from "vue";
import {
  Table,
  TableBody,
  TableHead,
  TableHeader,
  TableRow,
  TableCell,
} from "@/components/ui/table";
import { InputDefinition } from "@/types/protocol";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useValueStore } from "@/stores/valueStore";
import ArgumentFloat from "@/components/inputs/ArgumentFloat.vue";
import ArgumentInt from "@/components/inputs/ArgumentInt.vue";
import ArgumentBool from "@/components/inputs/ArgumentBool.vue";
import ArgumentString from "@/components/inputs/ArgumentString.vue";
import ArgumentSelect from "@/components/inputs/ArgumentSelect.vue";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
  InputGroupText,
} from "@/components/ui/input-group";
import { Search, X } from "@lucide/vue";
import {
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion";

const values = useValueStore();

const tabsValue = ref<number>(0);
const searchString = ref<string>("");
const query = computed(() => searchString.value.trim().toLowerCase());

const inputs = computed(() => {
  return values.description?.groups
    ?.map((group) => group.inputs)
    .flat(1) as InputDefinition[];
});

const tabs = computed(() => {
  if (!!values.description) {
    const t: {
      title: string;
      icon?: Component;
      filter: (input: InputDefinition) => boolean;
    }[] = [];

    t.push(
      ...values.description.groups.map((gr) => ({
        title: gr.name,
        filter: (input: InputDefinition): boolean =>
          gr.inputs?.some((pp) => pp.id === input.id) ?? false,
      })),
    );

    t.push({
      title: "Suche",
      icon: Search,
      filter: (input: InputDefinition) => {
        if (!query.value) {
          return true;
        } else {
          return input.label.toLowerCase().includes(query.value);
        }
      },
    });

    return t;
  }
});
</script>

<template>
  <AccordionItem value="inputs">
    <AccordionTrigger>Inputs</AccordionTrigger>
    <AccordionContent>
      <div
        v-if="!!values.description"
        class="rounded-md border flex flex-col gap-2 items-center"
      >
        <Tabs v-model="tabsValue">
          <TabsList class="mx-auto mt-2">
            <TabsTrigger v-for="(tab, ii) in tabs" :key="ii" :value="ii">
              <component :is="tab.icon" v-if="tab.icon" class="size-4" />
              {{ tab.title }}
            </TabsTrigger>
          </TabsList>
        </Tabs>

        <div>
          <!-- Search-input -->
          <InputGroup
            class="p-1 pb-0 w-auto"
            v-show="tabsValue === (tabs?.length ?? 0) - 1"
          >
            <InputGroupInput placeholder="Suche" v-model="searchString" />
            <InputGroupAddon> <InputGroupText /> </InputGroupAddon>
            <InputGroupAddon align="inline-end">
              <InputGroupButton
                size="icon-xs"
                class="mr-1"
                @click="searchString = ''"
              >
                <X />
              </InputGroupButton>
            </InputGroupAddon>
          </InputGroup>

          <!-- table -->
          <Table class="w-auto debug">
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Value</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <template v-for="input in inputs" :key="input.id">
                <TableRow v-if="tabs?.[tabsValue].filter(input)">
                  <TableCell>
                    {{ input.label }}
                    <div class="text-xs text-gray-500 whitespace-pre-line">
                      {{ input.description }}
                    </div>
                  </TableCell>
                  <TableCell>
                    <ArgumentFloat
                      v-if="input.type === 'float'"
                      :argument="input"
                    />
                    <ArgumentInt
                      v-else-if="input.type === 'int'"
                      :argument="input"
                    />
                    <ArgumentBool
                      v-else-if="input.type === 'bool'"
                      :argument="input"
                    />
                    <ArgumentString
                      v-else-if="input.type === 'string'"
                      :argument="input"
                    />
                    <ArgumentSelect
                      v-else-if="input.type === 'select'"
                      :argument="input"
                    />
                  </TableCell>
                </TableRow>
              </template>
            </TableBody>
          </Table>
        </div>
      </div>
    </AccordionContent>
  </AccordionItem>
</template>
