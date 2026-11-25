import { h, defineComponent } from 'vue'

// ===== Navigation Icons =====
export const HomeIcon = defineComponent({
  name: 'HomeIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z' }),
      h('polyline', { points: '9 22 9 12 15 12 15 22' })
    ])
  }
})

export const DocumentPlusIcon = defineComponent({
  name: 'DocumentPlusIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z' }),
      h('polyline', { points: '14 2 14 8 20 8' }),
      h('line', { x1: '12', y1: '18', x2: '12', y2: '12' }),
      h('line', { x1: '9', y1: '15', x2: '15', y2: '15' })
    ])
  }
})

export const UserCircleIcon = defineComponent({
  name: 'UserCircleIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z' })
    ])
  }
})

export const MagnifyingGlassIcon = defineComponent({
  name: 'MagnifyingGlassIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '11', cy: '11', r: '8' }),
      h('line', { x1: '21', y1: '21', x2: '16.65', y2: '16.65' })
    ])
  }
})

export const DocumentListIcon = defineComponent({
  name: 'DocumentListIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z' }),
      h('polyline', { points: '14 2 14 8 20 8' }),
      h('line', { x1: '16', y1: '13', x2: '8', y2: '13' }),
      h('line', { x1: '16', y1: '17', x2: '8', y2: '17' }),
      h('polyline', { points: '10 9 9 9 8 9' })
    ])
  }
})

export const ChartBarIcon = defineComponent({
  name: 'ChartBarIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('line', { x1: '18', y1: '20', x2: '18', y2: '10' }),
      h('line', { x1: '12', y1: '20', x2: '12', y2: '4' }),
      h('line', { x1: '6', y1: '20', x2: '6', y2: '14' })
    ])
  }
})

export const AcademicCapIcon = defineComponent({
  name: 'AcademicCapIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M21.42 10.922a1 1 0 0 0-.019-1.838L12.92 1.4l-8.5 9.5a1 1 0 0 0 0 1.82l8.5 9.5a1 1 0 0 0 .707.18 1 1 0 0 0 .313-.693V12.34l8.5-9.5a1 1 0 0 0-.019-1.838z' }),
      h('path', { d: 'M22 10v6' }),
      h('path', { d: 'M6 10v6' })
    ])
  }
})

export const BuildingOfficeIcon = defineComponent({
  name: 'BuildingOfficeIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M22 10V6a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2v4' }),
      h('path', { d: 'M6 10v10' }),
      h('path', { d: 'M18 10v10' }),
      h('path', { d: 'M8 10h8' })
    ])
  }
})

export const ClipboardDocumentListIcon = defineComponent({
  name: 'ClipboardDocumentListIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('rect', { x: '2', y: '4', width: '20', height: '16', rx: '2' }),
      h('path', { d: 'M16 4v4' }),
      h('path', { d: 'M8 4v4' }),
      h('path', { d: 'M3 10h18' }),
      h('path', { d: 'M8 14h10' }),
      h('path', { d: 'M8 18h7' })
    ])
  }
})

export const MapIcon = defineComponent({
  name: 'MapIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('polygon', { points: '3 6 9 3 15 6 21 3 21 18 15 21 9 18 3 21 3 6' }),
      h('line', { x1: '9', y1: '3', x2: '9', y2: '18' }),
      h('line', { x1: '15', y1: '6', x2: '15', y2: '21' })
    ])
  }
})

// ===== Action Icons =====
export const CogIcon = defineComponent({
  name: 'CogIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '12', cy: '12', r: '3' }),
      h('path', { d: 'M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z' })
    ])
  }
})

export const BellIcon = defineComponent({
  name: 'BellIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9' }),
      h('path', { d: 'M13.73 21a2 2 0 0 1-3.46 0' })
    ])
  }
})

export const HelpIcon = defineComponent({
  name: 'HelpIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '12', cy: '12', r: '10' }),
      h('path', { d: 'M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3' }),
      h('line', { x1: '12', y1: '17', x2: '12.01', y2: '17' })
    ])
  }
})

export const EnvelopeIcon = defineComponent({
  name: 'EnvelopeIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z' }),
      h('polyline', { points: '22,6 12,13 2,6' })
    ])
  }
})

export const LogoutIcon = defineComponent({
  name: 'LogoutIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4' }),
      h('polyline', { points: '16 17 21 12 16 7' }),
      h('line', { x1: '21', y1: '12', x2: '9', y2: '12' })
    ])
  }
})

export const ChevronRightIcon = defineComponent({
  name: 'ChevronRightIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('polyline', { points: '9 18 15 12 9 6' })
    ])
  }
})

export const ChevronLeftIcon = defineComponent({
  name: 'ChevronLeftIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('polyline', { points: '15 18 9 12 15 6' })
    ])
  }
})

export const ChevronDownIcon = defineComponent({
  name: 'ChevronDownIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('polyline', { points: '6 9 12 15 18 9' })
    ])
  }
})

export const CheckIcon = defineComponent({
  name: 'CheckIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '3', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('polyline', { points: '20 6 9 17 4 12' })
    ])
  }
})

export const XIcon = defineComponent({
  name: 'XIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('line', { x1: '18', y1: '6', x2: '6', y2: '18' }),
      h('line', { x1: '6', y1: '6', x2: '18', y2: '18' })
    ])
  }
})

export const AlertCircleIcon = defineComponent({
  name: 'AlertCircleIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '12', cy: '12', r: '10' }),
      h('line', { x1: '12', y1: '8', x2: '12', y2: '12' }),
      h('line', { x1: '12', y1: '16', x2: '12.01', y2: '16' })
    ])
  }
})

export const InfoIcon = defineComponent({
  name: 'InfoIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '12', cy: '12', r: '10' }),
      h('line', { x1: '12', y1: '16', x2: '12', y2: '12' }),
      h('line', { x1: '12', y1: '8', x2: '12.01', y2: '8' })
    ])
  }
})

export const UploadIcon = defineComponent({
  name: 'UploadIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4' }),
      h('polyline', { points: '17 8 12 3 7 8' }),
      h('line', { x1: '12', y1: '3', x2: '12', y2: '15' })
    ])
  }
})

export const DownloadIcon = defineComponent({
  name: 'DownloadIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4' }),
      h('polyline', { points: '7 10 12 15 17 10' }),
      h('line', { x1: '12', y1: '15', x2: '12', y2: '3' })
    ])
  }
})

export const FileTextIcon = defineComponent({
  name: 'FileTextIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z' }),
      h('polyline', { points: '14 2 14 8 20 8' }),
      h('line', { x1: '16', y1: '13', x2: '8', y2: '13' }),
      h('line', { x1: '16', y1: '17', x2: '8', y2: '17' }),
      h('polyline', { points: '10 9 9 9 8 9' })
    ])
  }
})

export const CalendarIcon = defineComponent({
  name: 'CalendarIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('rect', { x: '3', y: '4', width: '18', height: '18', rx: '2', ry: '2' }),
      h('line', { x1: '16', y1: '2', x2: '16', y2: '6' }),
      h('line', { x1: '8', y1: '2', x2: '8', y2: '6' }),
      h('line', { x1: '3', y1: '10', x2: '21', y2: '10' })
    ])
  }
})

export const PhoneIcon = defineComponent({
  name: 'PhoneIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M22 16.92v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07 19.5 19.5 0 0 1-6-6 19.79 19.79 0 0 1-3.07-8.67A2 2 0 0 1 4.11 2h3a2 2 0 0 1 2 1.72 12.84 12.84 0 0 0 .7 2.81 2 2 0 0 1-.45 2.11L8.09 9.91a16 16 0 0 0 6 6l1.27-1.27a2 2 0 0 1 2.11-.45 12.84 12.84 0 0 0 2.81.7A2 2 0 0 1 22 16.92z' })
    ])
  }
})

export const MailIcon = defineComponent({
  name: 'MailIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z' }),
      h('polyline', { points: '22,6 12,13 2,6' })
    ])
  }
})

export const MapPinIcon = defineComponent({
  name: 'MapPinIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0 1 18 0z' }),
      h('circle', { cx: '12', cy: '10', r: '3' })
    ])
  }
})

export const GraduationCapIcon = defineComponent({
  name: 'GraduationCapIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M21.42 10.922a1 1 0 0 0-.019-1.838L12.92 1.4l-8.5 9.5a1 1 0 0 0 0 1.82l8.5 9.5a1 1 0 0 0 .707.18 1 1 0 0 0 .313-.693V12.34l8.5-9.5a1 1 0 0 0-.019-1.838z' })
    ])
  }
})

export const AwardIcon = defineComponent({
  name: 'AwardIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '12', cy: '8', r: '7' }),
      h('polyline', { points: '8.21 13.89 7 23 12 20 17 23 15.79 13.88' })
    ])
  }
})

export const ClockIcon = defineComponent({
  name: 'ClockIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '12', cy: '12', r: '10' }),
      h('polyline', { points: '12 6 12 12 16 14' })
    ])
  }
})

export const ShieldCheckIcon = defineComponent({
  name: 'ShieldCheckIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z' }),
      h('path', { d: 'M9 12l2 2 4-4' })
    ])
  }
})

export const CheckCircleIcon = defineComponent({
  name: 'CheckCircleIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '12', cy: '12', r: '10' }),
      h('polyline', { points: '16 8 12 12 8 16' })
    ])
  }
})

export const ExclamationTriangleIcon = defineComponent({
  name: 'ExclamationTriangleIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z' }),
      h('line', { x1: '12', y1: '9', x2: '12', y2: '13' }),
      h('line', { x1: '12', y1: '17', x2: '12.01', y2: '17' })
    ])
  }
})

export const ExclamationCircleIcon = defineComponent({
  name: 'ExclamationCircleIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '12', cy: '12', r: '10' }),
      h('line', { x1: '12', y1: '8', x2: '12', y2: '12' }),
      h('line', { x1: '12', y1: '16', x2: '12.01', y2: '16' })
    ])
  }
})

export const UsersIcon = defineComponent({
  name: 'UsersIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2' }),
      h('circle', { cx: '9', cy: '7', r: '4' }),
      h('path', { d: 'M23 21v-2a4 4 0 0 0-3-3.87' }),
      h('path', { d: 'M16 3.13a4 4 0 0 1 0 7.75' })
    ])
  }
})

export const ImageIcon = defineComponent({
  name: 'ImageIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('rect', { x: '3', y: '3', width: '18', height: '18', rx: '2', ry: '2' }),
      h('circle', { cx: '8.5', cy: '8.5', r: '1.5' }),
      h('polyline', { points: '21 15 16 10 5 21' })
    ])
  }
})

export const ArrowRightIcon = defineComponent({
  name: 'ArrowRightIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('line', { x1: '5', y1: '12', x2: '19', y2: '12' }),
      h('polyline', { points: '12 5 19 12 12 19' })
    ])
  }
})

export const EyeIcon = defineComponent({
  name: 'EyeIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z' }),
      h('circle', { cx: '12', cy: '12', r: '3' })
    ])
  }
})

export const EyeOffIcon = defineComponent({
  name: 'EyeOffIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19m-6.72-1.07a3 3 0 1 1-4.24-4.24' }),
      h('line', { x1: '1', y1: '1', x2: '23', y2: '23' })
    ])
  }
})

export const HistoryIcon = defineComponent({
  name: 'HistoryIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '12', cy: '12', r: '10' }),
      h('polyline', { points: '12 6 12 12 16 14' }),
      h('path', { d: 'M8 14H5a2 2 0 0 1 0-4h15a2 2 0 0 1 0 4h-3' })
    ])
  }
})

export const BadgeCheckIcon = defineComponent({
  name: 'BadgeCheckIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M3 5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5z' }),
      h('path', { d: 'M9 12l2 2 4-4' })
    ])
  }
})

export const XCircleIcon = defineComponent({
  name: 'XCircleIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '12', cy: '12', r: '10' }),
      h('line', { x1: '15', y1: '9', x2: '9', y2: '15' }),
      h('line', { x1: '9', y1: '9', x2: '15', y2: '15' })
    ])
  }
})

export const AlertTriangleIcon = defineComponent({
  name: 'AlertTriangleIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z' }),
      h('line', { x1: '12', y1: '9', x2: '12', y2: '13' }),
      h('line', { x1: '12', y1: '17', x2: '12.01', y2: '17' })
    ])
  }
})

export const SearchIcon = defineComponent({
  name: 'SearchIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '11', cy: '11', r: '8' }),
      h('line', { x1: '21', y1: '21', x2: '16.65', y2: '16.65' })
    ])
  }
})

export const SearchOffIcon = defineComponent({
  name: 'SearchOffIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '11', cy: '11', r: '8' }),
      h('line', { x1: '21', y1: '21', x2: '16.65', y2: '16.65' }),
      h('line', { x1: '1', y1: '1', x2: '23', y2: '23' })
    ])
  }
})

export const ArrowUpDownIcon = defineComponent({
  name: 'ArrowUpDownIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('polyline', { points: '23 4 12 13 1 4' }),
      h('polyline', { points: '1 20 12 11 23 20' })
    ])
  }
})

export const ArrowUpIcon = defineComponent({
  name: 'ArrowUpIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('polyline', { points: '18 15 12 9 6 15' }),
      h('line', { x1: '12', y1: '6', x2: '12', y2: '18' })
    ])
  }
})

export const ArrowDownIcon = defineComponent({
  name: 'ArrowDownIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('polyline', { points: '6 9 12 15 18 9' }),
      h('line', { x1: '12', y1: '6', x2: '12', y2: '18' })
    ])
  }
})

export const InboxIcon = defineComponent({
  name: 'InboxIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2h6l2-3h6l2 3h6a2 2 0 0 1 2 2z' }),
      h('polyline', { points: '22 6 12 13 2 6' })
    ])
  }
})

export const MessageSquareIcon = defineComponent({
  name: 'MessageSquareIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z' })
    ])
  }
})

export const EditIcon = defineComponent({
  name: 'EditIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7' }),
      h('path', { d: 'M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z' })
    ])
  }
})

export const LockIcon = defineComponent({
  name: 'LockIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('rect', { x: '3', y: '11', width: '18', height: '11', rx: '2', ry: '2' }),
      h('path', { d: 'M7 11V7a5 5 0 0 1 10 0v4' })
    ])
  }
})

export const BuildingOffice2Icon = defineComponent({
  name: 'BuildingOffice2Icon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M22 10V6a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2v4' }),
      h('path', { d: 'M6 10v10' }),
      h('path', { d: 'M18 10v10' }),
      h('path', { d: 'M8 10h8' }),
      h('path', { d: 'M6 14h12' })
    ])
  }
})

export const BuildingLibraryIcon = defineComponent({
  name: 'BuildingLibraryIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M22 10V6a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2v4' }),
      h('path', { d: 'M6 10v10' }),
      h('path', { d: 'M18 10v10' }),
      h('path', { d: 'M8 10h8' }),
      h('path', { d: 'M6 14h12' }),
      h('path', { d: 'M6 18h12' })
    ])
  }
})

export const GovernmentIcon = defineComponent({
  name: 'GovernmentIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M12 2L2 7l10 5 10-5-10-5z' }),
      h('path', { d: 'M2 17l10 5 10-5' }),
      h('path', { d: 'M2 12l10 5 10-5' }),
      h('path', { d: 'M7 21v-4a2 2 0 0 1 2-2h6a2 2 0 0 1 2 2v4' })
    ])
  }
})

export const UserCheckIcon = defineComponent({
  name: 'UserCheckIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2' }),
      h('circle', { cx: '9', cy: '7', r: '4' }),
      h('polyline', { points: '17 11 19 13 22 10' })
    ])
  }
})

export const DocumentCheckIcon = defineComponent({
  name: 'DocumentCheckIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z' }),
      h('polyline', { points: '14 2 14 8 20 8' }),
      h('polyline', { points: '16 13 20 17 22 9' })
    ])
  }
})

export const DownloadCloudIcon = defineComponent({
  name: 'DownloadCloudIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M12 18v-6' }),
      h('path', { d: 'M8 15l4 3 4-3' }),
      h('path', { d: 'M20.88 18.09A5 5 0 0 0 18 9h-1.26A8 8 0 1 0 3 16.29' })
    ])
  }
})

export const LinkIcon = defineComponent({
  name: 'LinkIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71' }),
      h('path', { d: 'M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71' })
    ])
  }
})

export const ShieldIcon = defineComponent({
  name: 'ShieldIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z' })
    ])
  }
})

export const GlobeIcon = defineComponent({
  name: 'GlobeIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '12', cy: '12', r: '10' }),
      h('line', { x1: '2', y1: '12', x2: '22', y2: '12' }),
      h('path', { d: 'M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z' })
    ])
  }
})

export const ChevronUpIcon = defineComponent({
  name: 'ChevronUpIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('polyline', { points: '18 15 12 9 6 15' })
    ])
  }
})

export const PlusIcon = defineComponent({
  name: 'PlusIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('line', { x1: '12', y1: '5', x2: '12', y2: '19' }),
      h('line', { x1: '5', y1: '12', x2: '19', y2: '12' })
    ])
  }
})

export const MinusIcon = defineComponent({
  name: 'MinusIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('line', { x1: '5', y1: '12', x2: '19', y2: '12' })
    ])
  }
})

export const MoreHorizontalIcon = defineComponent({
  name: 'MoreHorizontalIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '12', cy: '12', r: '1' }),
      h('circle', { cx: '19', cy: '12', r: '1' }),
      h('circle', { cx: '5', cy: '12', r: '1' })
    ])
  }
})

export const FilterIcon = defineComponent({
  name: 'FilterIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('polygon', { points: '22 3 2 3 10 12.46 10 19 14 21 14 12.46 22 3' })
    ])
  }
})

export const PrinterIcon = defineComponent({
  name: 'PrinterIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M6 9V2a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v7' }),
      h('path', { d: 'M6 18H4a2 2 0 0 1-2-2v-5' }),
      h('path', { d: 'M18 18h2a2 2 0 0 0 2-2v-5' }),
      h('rect', { x: '6', y: '14', width: '12', height: '8' })
    ])
  }
})

export const ShareIcon = defineComponent({
  name: 'ShareIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '18', cy: '5', r: '3' }),
      h('circle', { cx: '6', cy: '12', r: '3' }),
      h('circle', { cx: '18', cy: '19', r: '3' }),
      h('line', { x1: '8.59', y1: '13.51', x2: '15.42', y2: '17.49' }),
      h('line', { x1: '15.41', y1: '6.51', x2: '8.59', y2: '10.49' })
    ])
  }
})

export const RefreshCwIcon = defineComponent({
  name: 'RefreshCwIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M21 12a9 9 0 0 0-9-9 9.75 9.75 0 0 0-6.74 2.74L3 8' }),
      h('path', { d: 'M3 16h5v5' }),
      h('path', { d: 'M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 16' }),
      h('path', { d: 'M21 8v5h-5' })
    ])
  }
})

export const ArrowRightFromLineIcon = defineComponent({
  name: 'ArrowRightFromLineIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('line', { x1: '5', y1: '12', x2: '19', y2: '12' }),
      h('polyline', { points: '12 5 19 12 12 19' }),
      h('line', { x1: '5', y1: '5', x2: '5', y2: '19' })
    ])
  }
})

export const TrashIcon = defineComponent({
  name: 'TrashIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('polyline', { points: '3 6 5 6 21 6' }),
      h('path', { d: 'M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2' })
    ])
  }
})

export const FileIcon = defineComponent({
  name: 'FileIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z' }),
      h('polyline', { points: '14 2 14 8 20 8' })
    ])
  }
})

export const UserPlusIcon = defineComponent({
  name: 'UserPlusIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2' }),
      h('circle', { cx: '9', cy: '7', r: '4' }),
      h('line', { x1: '19', y1: '9', x2: '19', y2: '15' }),
      h('line', { x1: '16', y1: '12', x2: '22', y2: '12' })
    ])
  }
})

export const ClipboardIcon = defineComponent({
  name: 'ClipboardIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('rect', { x: '2', y: '4', width: '20', height: '16', rx: '2' }),
      h('path', { d: 'M16 4v4' }),
      h('path', { d: 'M8 4v4' }),
      h('path', { d: 'M3 10h18' })
    ])
  }
})

export const SettingsIcon = defineComponent({
  name: 'SettingsIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '12', cy: '12', r: '3' }),
      h('path', { d: 'M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z' })
    ])
  }
})

export const BarChartIcon = defineComponent({
  name: 'BarChartIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('line', { x1: '18', y1: '20', x2: '18', y2: '10' }),
      h('line', { x1: '12', y1: '20', x2: '12', y2: '4' }),
      h('line', { x1: '6', y1: '20', x2: '6', y2: '14' })
    ])
  }
})

export const PieChartIcon = defineComponent({
  name: 'PieChartIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M21.21 15.89A10 10 0 1 1 8 2.83' }),
      h('path', { d: 'M22 12A10 10 0 0 0 12 2v10z' })
    ])
  }
})

export const TrendingUpIcon = defineComponent({
  name: 'TrendingUpIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('polyline', { points: '23 6 13.5 15.5 8.5 10.5 1 18' }),
      h('polyline', { points: '17 18 23 18 23 12' })
    ])
  }
})

export const DollarSignIcon = defineComponent({
  name: 'DollarSignIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('line', { x1: '12', y1: '1', x2: '12', y2: '23' }),
      h('path', { d: 'M17 5H9.5a3.5 3.5 0 0 0 0 7h5a3.5 3.5 0 0 1 0 7H6' })
    ])
  }
})

export const PercentIcon = defineComponent({
  name: 'PercentIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('line', { x1: '19', y1: '5', x2: '5', y2: '19' }),
      h('circle', { cx: '6.5', cy: '6.5', r: '1.5' }),
      h('circle', { cx: '17.5', cy: '17.5', r: '1.5' })
    ])
  }
})

export const ClipboardListIcon = defineComponent({
  name: 'ClipboardListIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('rect', { x: '2', y: '4', width: '20', height: '16', rx: '2' }),
      h('path', { d: 'M16 4v4' }),
      h('path', { d: 'M8 4v4' }),
      h('path', { d: 'M3 10h18' }),
      h('path', { d: 'M8 14h10' }),
      h('path', { d: 'M8 18h7' })
    ])
  }
})

export const ArrowLeftIcon = defineComponent({
  name: 'ArrowLeftIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('line', { x1: '19', y1: '12', x2: '5', y2: '12' }),
      h('polyline', { points: '12 19 5 12 12 5' })
    ])
  }
})

export const UserIcon = defineComponent({
  name: 'UserIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('path', { d: 'M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2' }),
      h('circle', { cx: '12', cy: '7', r: '4' })
    ])
  }
})

export const GlobeAltIcon = defineComponent({
  name: 'GlobeAltIcon',
  inheritAttrs: false,
  setup(_, { attrs }) {
    return () => h('svg', { ...attrs, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon' }, [
      h('circle', { cx: '12', cy: '12', r: '10' }),
      h('line', { x1: '2', y1: '12', x2: '22', y2: '12' }),
      h('path', { d: 'M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z' })
    ])
  }
})