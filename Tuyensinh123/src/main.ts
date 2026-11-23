import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'

// Design System - Import first for CSS variables
import './styles/design-tokens.css'
import './styles/global.css'

// Taste UI Design Tokens (override if needed)
import './styles/taste-overrides.css'

// Global components registration
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Select from '@/components/ui/Select.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Avatar from '@/components/ui/Avatar.vue'
import Table from '@/components/ui/Table.vue'
import Stepper from '@/components/ui/Stepper.vue'
import Skeleton from '@/components/ui/Skeleton.vue'
import Toast from '@/components/ui/Toast.vue'
import Alert from '@/components/ui/Alert.vue'

const app = createApp(App)

const pinia = createPinia()
app.use(pinia)
app.use(router)

// Register global UI components
app.component('Button', Button)
app.component('Input', Input)
app.component('Select', Select)
app.component('Card', Card)
app.component('Badge', Badge)
app.component('Avatar', Avatar)
app.component('Table', Table)
app.component('Stepper', Stepper)
app.component('Skeleton', Skeleton)
app.component('Toast', Toast)
app.component('Alert', Alert)

// Mount
app.mount('#app')