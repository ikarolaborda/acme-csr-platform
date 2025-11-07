import { ref, computed, onMounted, onUnmounted } from 'vue'

// Tailwind CSS breakpoints
const breakpoints = {
  xs: 480,
  sm: 640,
  md: 768,
  lg: 1024,
  xl: 1280,
  '2xl': 1536,
  '3xl': 1920
}

export function useBreakpoints() {
  const windowWidth = ref(0)

  const updateWidth = () => {
    windowWidth.value = window.innerWidth
  }

  onMounted(() => {
    updateWidth()
    window.addEventListener('resize', updateWidth)
  })

  onUnmounted(() => {
    window.removeEventListener('resize', updateWidth)
  })

  // Current breakpoint
  const current = computed(() => {
    const width = windowWidth.value
    if (width >= breakpoints['3xl']) return '3xl'
    if (width >= breakpoints['2xl']) return '2xl'
    if (width >= breakpoints.xl) return 'xl'
    if (width >= breakpoints.lg) return 'lg'
    if (width >= breakpoints.md) return 'md'
    if (width >= breakpoints.sm) return 'sm'
    if (width >= breakpoints.xs) return 'xs'
    return 'xs'
  })

  // Breakpoint checks
  const isXs = computed(() => windowWidth.value < breakpoints.sm)
  const isSm = computed(() => windowWidth.value >= breakpoints.sm && windowWidth.value < breakpoints.md)
  const isMd = computed(() => windowWidth.value >= breakpoints.md && windowWidth.value < breakpoints.lg)
  const isLg = computed(() => windowWidth.value >= breakpoints.lg && windowWidth.value < breakpoints.xl)
  const isXl = computed(() => windowWidth.value >= breakpoints.xl && windowWidth.value < breakpoints['2xl'])
  const is2xl = computed(() => windowWidth.value >= breakpoints['2xl'] && windowWidth.value < breakpoints['3xl'])
  const is3xl = computed(() => windowWidth.value >= breakpoints['3xl'])

  // Greater than or equal to
  const smAndUp = computed(() => windowWidth.value >= breakpoints.sm)
  const mdAndUp = computed(() => windowWidth.value >= breakpoints.md)
  const lgAndUp = computed(() => windowWidth.value >= breakpoints.lg)
  const xlAndUp = computed(() => windowWidth.value >= breakpoints.xl)
  const xl2AndUp = computed(() => windowWidth.value >= breakpoints['2xl'])
  const xl3AndUp = computed(() => windowWidth.value >= breakpoints['3xl'])

  // Less than
  const smAndDown = computed(() => windowWidth.value < breakpoints.md)
  const mdAndDown = computed(() => windowWidth.value < breakpoints.lg)
  const lgAndDown = computed(() => windowWidth.value < breakpoints.xl)
  const xlAndDown = computed(() => windowWidth.value < breakpoints['2xl'])
  const xl2AndDown = computed(() => windowWidth.value < breakpoints['3xl'])

  // Mobile/Desktop helpers
  const isMobile = computed(() => windowWidth.value < breakpoints.md)
  const isTablet = computed(() => windowWidth.value >= breakpoints.md && windowWidth.value < breakpoints.lg)
  const isDesktop = computed(() => windowWidth.value >= breakpoints.lg)

  return {
    // Raw width
    windowWidth,
    
    // Current breakpoint
    current,
    
    // Exact breakpoint checks
    isXs,
    isSm,
    isMd,
    isLg,
    isXl,
    is2xl,
    is3xl,
    
    // Range checks
    smAndUp,
    mdAndUp,
    lgAndUp,
    xlAndUp,
    xl2AndUp,
    xl3AndUp,
    smAndDown,
    mdAndDown,
    lgAndDown,
    xlAndDown,
    xl2AndDown,
    
    // Device type helpers
    isMobile,
    isTablet,
    isDesktop,
    
    // Utility function
    greaterThan: (breakpoint: keyof typeof breakpoints) => 
      computed(() => windowWidth.value > breakpoints[breakpoint]),
    
    lessThan: (breakpoint: keyof typeof breakpoints) => 
      computed(() => windowWidth.value < breakpoints[breakpoint]),
      
    between: (min: keyof typeof breakpoints, max: keyof typeof breakpoints) =>
      computed(() => windowWidth.value >= breakpoints[min] && windowWidth.value < breakpoints[max])
  }
}