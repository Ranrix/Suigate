import { createDictStore } from './dictStore'
import { getUserDict } from '@/composables/api/user'

export const useUserDictStore = createDictStore('userDict', getUserDict)