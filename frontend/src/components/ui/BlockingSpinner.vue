<script lang="ts">
export interface SpinnerMessage {
  Title: string;
  Description?: string;
}

const message = ref<SpinnerMessage | null>(null);

export function showBlockingSpinner(msg: SpinnerMessage) {
  message.value = msg;

  return () => {
    message.value = null;
  };
}
</script>

<script setup lang="ts">
import { ref } from "vue";
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogHeader,
  AlertDialogTitle,
} from "./alert-dialog";
import { Spinner } from "./spinner";
</script>

<template>
  <AlertDialog :open="message !== null">
    <AlertDialogContent>
      <AlertDialogHeader>
        <AlertDialogTitle>{{ message?.Title }}</AlertDialogTitle>
        <AlertDialogDescription>{{
          message?.Description
        }}</AlertDialogDescription>
      </AlertDialogHeader>
      <div>
        <Spinner class="size-8 mx-auto" />
      </div>
    </AlertDialogContent>
  </AlertDialog>
</template>
