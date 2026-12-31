<script>
    let { onend } = $props();
</script>

<div class="banner" role="alert" onanimationend={onend}>You blundered</div>

<style>
    /* Fixed over the board, but taps go through to the choices below. */
    .banner {
        position: fixed;
        top: 15%;
        left: 0;
        right: 0;
        z-index: 10;
        padding: 14px 16px;
        background: rgba(48, 48, 48, 0.92);
        color: #e02020;
        font-size: 32px;
        font-weight: 700;
        letter-spacing: 0.12em;
        text-align: center;
        text-transform: uppercase;
        pointer-events: none;
        animation: fade 1.5s ease both; /* in 0.3s, holds 0.7s, out 0.5s */
    }

    @keyframes fade {
        0% {
            opacity: 0;
        }
        20%,
        67% {
            opacity: 1;
        }
        100% {
            opacity: 0;
        }
    }
</style>
