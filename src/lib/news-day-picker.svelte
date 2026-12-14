<script lang="ts">
	import type { NewsDay } from '$generated/api';
	import { formatDayLong } from '@solairefr/gosvelte-front/format.js';
	import { t } from '@solairefr/gosvelte-front/i18n/i18n.svelte.js';

	interface Props {
		days: NewsDay[];
		value: string;
		onchange: (day: string) => void;
	}

	let { days, value = $bindable(), onchange }: Props = $props();

	const index = $derived(days.findIndex((item) => item.day === value));
	const selectedHasUnseen = $derived(index >= 0 && days[index].has_unseen);

	function selectDay(day: string): void {
		value = day;
		onchange(day);
	}
</script>

<div class="day-picker">
	<button
		type="button"
		class="btn btn-secondary"
		disabled={index === -1 || index >= days.length - 1}
		onclick={() => selectDay(days[index + 1].day)}
		aria-label={t('ui.previousDay')}>◀</button
	>
	<select
		{value}
		class:unseen={selectedHasUnseen}
		aria-label={t('ui.day')}
		onchange={(event) => selectDay(event.currentTarget.value)}
	>
		{#each days as item (item.day)}
			<option value={item.day} class:unseen={item.has_unseen}>{formatDayLong(item.day)}</option>
		{/each}
	</select>
	<button
		type="button"
		class="btn btn-secondary"
		disabled={index <= 0}
		onclick={() => selectDay(days[index - 1].day)}
		aria-label={t('ui.nextDay')}>▶</button
	>
</div>

<style>
	.day-picker {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
		max-width: 100%;
	}

	select {
		min-width: 0;
		text-transform: capitalize;
	}

	option {
		font-weight: 400;
	}

	select.unseen,
	option.unseen {
		font-weight: 700;
	}

	@media (max-width: 640px) {
		.day-picker {
			width: 100%;
		}

		select {
			flex: 1;
		}
	}
</style>
