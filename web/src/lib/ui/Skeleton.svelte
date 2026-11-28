<script lang="ts">
  interface Props {
    height?: string;
    width?: string;
  }
  let { height = '1rem', width = '100%' }: Props = $props();
</script>

<div class="sk" style:height style:width aria-hidden="true"></div>

<style>
  .sk {
    background: linear-gradient(90deg, var(--color-surface-2), var(--color-border), var(--color-surface-2));
    background-size: 200% 100%;
    animation: s 1.4s ease infinite;
    border-radius: 6px;
  }
  @keyframes s {
    to {
      background-position: -200% 0;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .sk {
      animation: none;
    }
  }
</style>
