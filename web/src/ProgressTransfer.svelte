<script>
    import { progressFromText, progressToText } from './lib/progressFile.js';
    import { activeDays, answers, flagged, notes, replaceProgress } from './lib/saved.js';

    let message = $state('');

    async function exportProgress() {
        message = '';
        const now = new Date();
        const text = progressToText({ flagged, answers, notes, activeDays }, now.toISOString());
        const name = `blunder-progress-${now.toLocaleDateString('sv')}`; // Swedish dates read 2026-12-25
        const json = new File([text], `${name}.json`, { type: 'application/json' });
        const plain = new File([text], `${name}.txt`, { type: 'text/plain' }); // some phones refuse to share .json

        const onPhone = window.matchMedia('(pointer: coarse)').matches;
        const shareable = onPhone && [json, plain].find((file) => navigator.canShare?.({ files: [file] }));
        if (!shareable) return download(json);
        try {
            await navigator.share({ files: [shareable] });
        } catch (e) {
            if (e.name !== 'AbortError') download(json); // AbortError: the share sheet was closed
        }
    }

    function download(file) {
        const link = document.createElement('a');
        link.href = URL.createObjectURL(file);
        link.download = file.name;
        link.click();
        setTimeout(() => URL.revokeObjectURL(link.href), 60_000);
    }

    async function importProgress(event) {
        const input = event.currentTarget;
        const file = input.files[0];
        if (!file) return;
        message = '';
        try {
            const progress = progressFromText(await file.text());
            const incoming = summary(Object.keys(progress.answers).length, progress.flagged.length, Object.keys(progress.notes).length);
            const current = summary(answers.size, flagged.size, notes.size);
            if (confirm(`Replace the progress on this device (${current}) with this file (${incoming})?`)) {
                replaceProgress(progress);
                message = `Imported ${incoming}.`;
            }
        } catch {
            message = 'This is not a progress file. Nothing was changed.';
        }
        input.value = ''; // so that the same file can be picked again
    }

    function summary(done, flags, noted) {
        return `${done} done, ${flags} flagged, ${noted} with a note`;
    }
</script>

<div class="transfer">
    <button class="link" disabled={answers.size + flagged.size + notes.size === 0} onclick={exportProgress}>Export progress</button>
    <label class="link">
        Import progress
        <input type="file" accept=".json,.txt,application/json,text/plain" onchange={importProgress} />
    </label>
</div>
<p class="muted" role="status">{message}</p>

<style>
    .transfer {
        display: flex;
        justify-content: space-between;
    }

    label {
        display: flex;
        align-items: center;
    }

    /* Hidden but still reachable with the keyboard. */
    input {
        position: absolute;
        width: 1px;
        height: 1px;
        opacity: 0;
    }

    label:focus-within {
        outline: 2px solid var(--color-primary);
    }

    p {
        text-align: center;
    }
</style>
