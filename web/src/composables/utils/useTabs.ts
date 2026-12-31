import { ref } from 'vue' 

export interface TabItem {
  title: string
  name: string
  path: string
  fixed?: boolean
  lastPath?: string
}
const tabs = ref<TabItem[]>([
  {
    title: 'Dashboard',
    name: 'Dashboard',
    path: '/dashboard',
    fixed: true
  }
]) 

export const useTabs = () => {
  const addTab = (tab: TabItem) => {
    const exists = tabs.value.find(
      //item => item.path === tab.path
      item => item.name === tab.name
    )
    if (!exists) {
      tabs.value.push(tab)
    }
  }



  const removeTab = (name: string) => {
    tabs.value = tabs.value.filter(
      item => item.name !== name
    )
  }

  const setTabs = (newTabs: TabItem[]) => { 
    tabs.value = newTabs
  }

  const updateTabLastPath = (name: string, path: string) => {
    const tab = tabs.value.find(item => item.name === name)
    if (tab) {
      tab.lastPath = path
    }
  }

  const closeOthers = (name: string) => {
    tabs.value = tabs.value.filter(
      item =>
        item.fixed ||
        item.name === name
    )
  }
  
  const closeAll = () => {
    tabs.value = tabs.value.filter(
      item => item.fixed
    )
  }
  return {
    tabs,
    addTab,
    removeTab,
    setTabs,
    updateTabLastPath,
    closeOthers,
    closeAll
  }
}