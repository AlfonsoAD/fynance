<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3';
import { ref } from 'vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import TextField from '@/components/TextField.vue';

const props = defineProps<{ name: string; url: string; canManage: boolean; archiveNote: string }>();
const editing = ref(false);
const archiveError = ref('');
const dialog = ref<InstanceType<typeof ConfirmDialog>>();
const form = useForm({ name: props.name });

function edit() {
    form.name = props.name;
    form.clearErrors();
    archiveError.value = '';
    editing.value = true;
}

function save() {
    form.put(props.url, { preserveScroll: true, onSuccess: () => (editing.value = false) });
}

function archive() {
    router.delete(props.url, {
        preserveScroll: true,
        onError: (errors) => (archiveError.value = errors.account ?? 'No se pudo archivar. Inténtalo de nuevo.'),
    });
}
</script>

<template>
    <li>
        <form
            v-if="editing"
            class="grid gap-3 border-b border-line py-4"
            @submit.prevent="save"
            @keydown.esc="editing = false"
        >
            <TextField v-model="form.name" label="Nombre" maxlength="60" required autofocus :error="form.errors.name" />
            <p v-if="archiveError" role="alert" class="font-semibold text-out">{{ archiveError }}</p>
            <div class="flex flex-wrap gap-x-6">
                <button class="link" :disabled="form.processing">
                    {{ form.processing ? 'Guardando…' : 'Guardar' }}
                </button>
                <button type="button" class="link" @click="editing = false">Cancelar</button>
                <button type="button" class="link ml-auto text-out" @click="dialog?.open()">Archivar</button>
            </div>
            <ConfirmDialog ref="dialog" :title="`¿Archivar ${name}?`" action="Sí, archivar" @confirm="archive">{{
                archiveNote
            }}</ConfirmDialog>
        </form>
        <div v-else class="row">
            <span class="font-semibold">{{ name }}</span>
            <span class="flex items-center gap-5">
                <slot />
                <button v-if="canManage" type="button" class="link" :aria-label="`Editar ${name}`" @click="edit">
                    Editar
                </button>
            </span>
        </div>
    </li>
</template>
