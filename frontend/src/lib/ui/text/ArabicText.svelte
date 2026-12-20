<script lang="ts">
  interface Props {
    text: string;
    size?: "sm" | "md" | "lg";
    class?: string;
  }

  let { text, size = "md", class: className = "" }: Props = $props();
</script>

<p lang="ar" dir="rtl" class="arabic {size === 'sm' ? 'arabic-sm' : ''} {size === 'lg' ? 'arabic-lg' : ''} {className}">{text}</p>

<style>
  .arabic {
    margin: 0;
  }
  .arabic-lg {
    font-size: 1.85em;
    line-height: 2.15;
  }
  .arabic-sm {
    font-size: 1.22em;
    line-height: 1.95;
  }
</style>
