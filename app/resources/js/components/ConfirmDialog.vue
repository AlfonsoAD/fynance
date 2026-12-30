<script setup lang="ts">
import { ref } from 'vue';

defineProps<{ title: string; action: string }>();
const emit = defineEmits<{ confirm: [] }>();
const dialog = ref<HTMLDialogElement>();

defineExpose({ open: () => dialog.value?.showModal() });

function confirm() {
    dialog.value?.close();
    emit('confirm');
}
</script>

<template>
    <dialog
        ref="dialog"
        :aria-label="title"
        class="m-auto w-[min(420px,calc(100vw-32px))] rounded-lg bg-paper p-6 text-ink backdrop:bg-black/60"
    >
        <h2 class="text-xl font-extrabold">{{ title }}</h2>
        <div class="mt-2 mb-5"><slot /></div>
        <button type="button" class="btn-primary btn-danger" @click="confirm">{{ action }}</button>
        <button type="button" class="link mt-2 w-full justify-center" autofocus @click="dialog?.close()">
            Cancelar
        </button>
    </dialog>
</template>
