<script setup lang="ts">
import BoolResult from "@/components/result/BoolResult.vue";
import NumberResult from "@/components/result/NumberResult.vue";
import TableResult from "@/components/result/TableResult.vue";
import TextResult from "@/components/result/TextResult.vue";
import {
  AccordionItem,
  AccordionTrigger,
  AccordionContent,
} from "@/components/ui/accordion";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useValueStore } from "@/stores/valueStore";

const valueStore = useValueStore();
</script>

<template>
  <AccordionItem
    value="results"
    v-if="!!valueStore.results && valueStore.results.results.length > 0"
  >
    <AccordionTrigger> Results </AccordionTrigger>
    <AccordionContent>
      <div
        v-if="!!valueStore.results && valueStore.results.results.length > 0"
        class="border rounded-md"
      >
        <Table class="mx-auto w-auto">
          <TableHeader>
            <TableRow>
              <TableHead>Name</TableHead>
              <TableHead>Value</TableHead>
              <TableHead>Unit</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="result in valueStore.results.results"
              :key="result.id"
            >
              <TableCell>
                {{ result.label }}
                <div class="text-xs text-gray-500 whitespace-pre-line">
                  {{ result.description }}
                </div>
              </TableCell>
              <NumberResult v-if="result.type === 'number'" :arg="result" />

              <TextResult v-else-if="result.type === 'text'" :arg="result" />

              <BoolResult v-else-if="result.type === 'bool'" :arg="result" />

              <TableResult v-else-if="result.type === 'table'" :arg="result" />
            </TableRow>
          </TableBody>
        </Table>
      </div>
    </AccordionContent>
  </AccordionItem>
</template>

<style scoped>
table {
  * {
    user-select: text;
  }
}
</style>
