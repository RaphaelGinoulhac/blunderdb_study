<script>
    let { onend } = $props();
</script>

<div class="banner" role="alert" onanimationend={onend}>You blundered</div>

<style>
    /* Centred on the board, but taps go through to the choices below. */
    .banner {
        position: absolute;
        top: 50%;
        left: 0;
        right: 0;
        transform: translateY(-50%);
        z-index: 10;
        padding: 14px 16px;
        background: rgba(48, 48, 48, 0.92);
        color: #e02020;
        font-family: 'Cinzel', serif;
        font-size: 32px;
        font-weight: 700;
        letter-spacing: 0.12em;
        text-align: center;
        text-transform: uppercase;
        pointer-events: none;
        animation: fade 2s ease both; /* in 0.3s, holds 1.1s, out 0.6s */
    }

    @keyframes fade {
        0% {
            opacity: 0;
        }
        15%,
        70% {
            opacity: 1;
        }
        100% {
            opacity: 0;
        }
    }
</style>
