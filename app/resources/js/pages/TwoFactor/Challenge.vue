<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import { ref } from 'vue';
import TextField from '@/components/TextField.vue';
import GuestLayout from '@/layouts/GuestLayout.vue';

const recovery = ref(false);
const form = useForm({ code: '' });

function swap() {
    recovery.value = !recovery.value;
    form.reset();
    form.clearErrors();
}
</script>

<template>
    <GuestLayout title="Falta un paso">
        <form class="grid gap-5" @submit.prevent="form.post('/two-factor', { onError: () => form.reset() })">
            <TextField
                v-if="recovery"
                key="recovery"
                v-model="form.code"
                label="Código de respaldo"
                autocomplete="off"
                autocapitalize="characters"
                spellcheck="false"
                required
                hint="Es uno de los que guardaste al activar la verificación. Cada uno sirve una vez."
                :error="form.errors.code"
            />
            <TextField
                v-else
                key="phone"
                v-model="form.code"
                label="Código de 6 dígitos"
                inputmode="numeric"
                autocomplete="one-time-code"
                required
                hint="Ábrelo en la app de códigos de tu teléfono."
                :error="form.errors.code"
            />
            <button class="btn-primary" :disabled="form.processing">
                {{ form.processing ? 'Entrando…' : 'Entrar' }}
            </button>
        </form>
        <button type="button" class="link mt-3" @click="swap">
            {{ recovery ? 'Usar el código de mi teléfono' : 'No tengo mi teléfono' }}
        </button>
        <div><Link href="/login" class="link">Entrar con otra cuenta</Link></div>
    </GuestLayout>
</template>
