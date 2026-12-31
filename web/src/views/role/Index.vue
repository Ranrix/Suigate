<template>
  <div class="role-page list-page-bg">
    <div class="page-header">
      <!-- <div>
        <div class="title">
          角色管理
        </div> 
      </div> -->
      <el-button type="primary" :icon="Plus" @click="handleAdd">
        {{ t('role.add') }}
      </el-button>
    </div>

    <!-- 查询区域 -->
    <div class="search-panel list-page-panel">
      <div class="search-left">
        <div class="query-item">
          <span class="query-label">
            {{ t('role.search.name') }}
          </span>
          <el-input v-model="queryForm.roleName" :placeholder="t('role.search.namePlaceholder')" clearable style="width: 200px" />
        </div>
        <div class="query-item">
          <span class="query-label">
            {{ t('role.search.code') }}
          </span>
          <el-input v-model="queryForm.roleCode" :placeholder="t('role.search.codePlaceholder')" clearable style="width: 200px" />
        </div>
        <div class="query-item">
          <span class="query-label">
            {{ t('role.search.status') }}
          </span>
          <el-select v-model="queryForm.status" :placeholder="t('status.all')" clearable style="width:120px">
            <el-option :label="t('status.enabled')" :value="1" />
            <el-option :label="t('status.disabled')" :value="0" />
          </el-select>
        </div>
      </div>

      <div class="search-right">
        <el-button type="primary" :icon="Search" @click="handleSearch">
          {{ t('actions.query') }}
        </el-button>
        <el-button :icon="Refresh" @click="resetSearch">
          {{ t('actions.reset') }}
        </el-button>
      </div>
    </div>

    <!-- 表格 -->
    <div class="table-wrapper list-page-panel">
      <div class="table-content">
        <el-table :data="tableData" height="100%">  
          <el-table-column prop="name" :label="t('role.table.name')" width="180" />
          <el-table-column prop="code" :label="t('role.table.code')" width="180" /> 
          <el-table-column prop="description" :label="t('role.table.description')" />
          <el-table-column prop="sort" :label="t('role.table.sort')" width="100" />
          <el-table-column :label="t('role.table.status')" width="100">
            <template #default="{ row }">
              <el-tag :type="row.status ? 'success' : 'danger'">
                {{ row.status ? t('status.enabled') : t('status.disabled') }}
              </el-tag>
            </template>
          </el-table-column> 

          <el-table-column :label="t('role.table.actions')" width="260" fixed="right">
            <template #default="{ row }">
              <el-button link type="primary" size="small" :icon="Edit" @click="handleEdit(row)">
                {{ t('actions.edit') }}
              </el-button>
              <el-button link type="warning" size="small" :icon="Lock" @click="openPermission(row)">
                {{ t('role.permission.button') }}
              </el-button>
              <el-button link type="danger" size="small"  :icon="Delete" @click="handleDelete(row)">
                {{ t('actions.delete') }}
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <!-- 分页 -->
      <div class="pagination list-page-panel">
        <el-pagination v-model:current-page="pagination.page" v-model:page-size="pagination.pageSize" background
          layout="total, sizes, prev, pager, next" :page-sizes="[12, 20, 50]" :total="filteredData.length" />
      </div>
    </div>
  </div>
  <el-dialog v-model="dialogVisible" :title="isEdit ? t('role.dialog.editTitle') : t('role.dialog.addTitle')" width="600px" :close-on-click-modal="false" >
    <el-form :model="roleForm" label-width="100px">
      <el-form-item :label="t('role.dialog.name')">
        <el-input v-model="roleForm.name" />
      </el-form-item>
      <el-form-item :label="t('role.dialog.code')">
        <el-input v-model="roleForm.code" />
      </el-form-item>
      <el-form-item :label="t('role.dialog.sort')">
        <el-input-number v-model="roleForm.sort" />
      </el-form-item>
      <el-form-item :label="t('role.dialog.status')">
        <el-switch v-model="roleForm.status" :active-value="1" :inactive-value="0" />
      </el-form-item>
      <el-form-item :label="t('role.dialog.description')">
        <el-input v-model="roleForm.description" type="textarea" :rows="3" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button :icon="Close" @click="dialogVisible = false">
        {{ t('actions.cancel') }}
      </el-button>
      <el-button type="primary" :icon="DocumentChecked" @click="submitForm">
        {{ t('actions.save') }}
      </el-button>
    </template>
  </el-dialog>


  <!-- 权限配置弹窗 -->
  <PermissionDialog ref="permDialogRef" :menu-tree="menuTree" :current-role="currentRole" :close-on-click-modal="false"
    @save="handleSavePermission" />
  <!-- <el-dialog
  v-model="permissionVisible"
  title="权限配置"
  width="700px"
>

  <div class="permission-toolbar">

    <el-button
      size="small"
      @click="checkAll"
    >
      全选
    </el-button>

    <el-button
      size="small"
      @click="clearAll"
    >
      清空
    </el-button>

  </div>
  <el-tree
    ref="treeRef"
    show-checkbox
    node-key="id"
    default-expand-all
    :data="menuTree"
    :props="{
      label: 'title',
      children: 'children'
    }"
  />

  <template #footer>
    <el-button
      @click="permissionVisible = false"
    >
      取消
    </el-button>
    <el-button
      type="primary"
      @click="savePermission"
    >
      保存权限
    </el-button>
  </template>
</el-dialog> -->
</template> 
<script setup lang="ts"> 
import { reactive, ref, nextTick, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessageBox, ElMessage, ElTree, ElTableColumn } from 'element-plus'
import { Plus, Edit, Search, Refresh, Delete, DocumentChecked, Close,Lock } from '@element-plus/icons-vue'
import { getRoleList, addRole, updateRole, deleteRole, saveRoleMenus, getRoleMenuIds } from '../../composables/api/role.ts'
import { getAllMenus } from '../../composables/api/menu.ts'
import type { RoleInfo, Role } from '../../composables/types/role.ts'
import type { MenuInfo } from '../../composables/types/menu.ts'
import PermissionDialog from './PermissionDialog.vue'
 
const { t } = useI18n({ useScope: 'global' })
const submitLoading = ref(false)
const dialogVisible = ref(false)
//const permissionVisible = ref(false)
const isEdit = ref(false)
const menuTree = ref<MenuInfo[]>([])  // 在本页请求菜单树接口
// const menuTree = ref([
//   {
//     id: 1,
//     title: '系统管理',
//     type: 1,
//     children: [
//       {
//         id: 11,
//         title: '用户管理',
//         permission: 'system:user:list',
//         type: 2,
//         children: [
//           { id: 111, title: '新增用户', permission: 'system:user:add', type: 3 },
//           { id: 112, title: '编辑用户', permission: 'system:user:edit', type: 3 },
//           { id: 113, title: '删除用户', permission: 'system:user:delete', type: 3 },
//         ]
//       },
//       {
//         id: 12,
//         title: '角色管理',
//         permission: 'system:role:list',
//         type: 2,
//         children: [
//           { id: 121, title: '新增角色', permission: 'system:role:add', type: 3 },
//           { id: 122, title: '编辑角色', permission: 'system:role:edit', type: 3 },
//           { id: 123, title: '删除角色', permission: 'system:role:delete', type: 3 },
//           { id: 124, title: '分配权限', permission: 'system:role:assign', type: 3 },
//         ]
//       }
//     ]
//   },
//   {
//     id: 2,
//     title: '内容管理',
//     type: 1,
//     children: [
//       {
//         id: 21,
//         title: '文章管理',
//         permission: 'content:article:list',
//         type: 2,
//         children: [
//           { id: 211, title: '发布文章', permission: 'content:article:add', type: 3 },
//           { id: 212, title: '编辑文章', permission: 'content:article:edit', type: 3 },
//           { id: 213, title: '删除文章', permission: 'content:article:delete', type: 3 },
//           { id: 214, title: '导出数据', permission: 'content:article:export', type: 3 },
//         ]
//       },
//       {
//         id: 22,
//         title: '分类管理',
//         permission: 'content:category:list',
//         type: 2,
//         children: [
//           { id: 221, title: '新增分类', permission: 'content:category:add', type: 3 },
//           { id: 222, title: '编辑分类', permission: 'content:category:edit', type: 3 },
//           { id: 223, title: '删除分类', permission: 'content:category:delete', type: 3 },
//         ]
//       }
//     ]
//   }
// ])

//const currentRoleId = ref<number>()
const roleForm = reactive({
  id: 0,
  name: '',
  code: '',
  sort: 0,
  status: 1,
  description: ''
})

const pagination = reactive({
  page: 1,
  pageSize: 12
})

// const treeRef = ref<InstanceType<typeof ElTree>>()
const queryForm = reactive({
  roleName: '',
  roleCode: '',
  status: '' as '' | 0 | 1
})

// const tableData = ref([
//   {
//     id: 1,
//     name: '超级管理员',
//     code: 'admin',
//     description: '系统最高权限',
//     sort: 0,
//     status: 1
//   },
//   {
//     id: 2,
//     name: '销售主管',
//     code: 'sales',
//     description: '负责销售业务',
//     sort: 1,
//     status: 1
//   },
//   {
//     id: 3,
//     name: '客服人员',
//     code: 'customer',
//     description: '负责客户服务',
//     sort: 2,
//     status: 1
//   }
// ])

// ─── 加载列表 ─────────────────────────────────────────────────
const sourceData = ref<RoleInfo[]>([])
const loading = ref(false)
const loadRoles = async () => {
  loading.value = true
  try {
    const res = await getRoleList()
    sourceData.value = res.data.list
  } catch (e: any) {
    ElMessage.error(e.message ?? t('role.messages.listFailed'))
  } finally {
    loading.value = false
  }

}
const loadtree = async () => {
  const res = await getAllMenus()
  menuTree.value = res.data
}
onMounted(() => {
  loadRoles()
  loadtree()
}
)
// 搜索
const handleSearch = () => {
  pagination.page = 1
}

// 重置搜索
const resetSearch = () => {
  queryForm.roleName = ''
  queryForm.roleCode = ''
  queryForm.status = ''
  pagination.page = 1
}

// 搜索过滤
const filteredData = computed(() => {
  return sourceData.value.filter(item => {
    const roleNameMatch =
      !queryForm.roleName ||
      item.name.includes(queryForm.roleName)
    const roleCodeMatch =
      !queryForm.roleCode ||
      item.code.includes(queryForm.roleCode)
    const statusMatch = queryForm.status == null || queryForm.status === '' || item.status === queryForm.status
    return roleNameMatch && roleCodeMatch && statusMatch
  })
})

// 分页数据
const tableData = computed(() => {
  const start = (pagination.page - 1) * pagination.pageSize
  const end = start + pagination.pageSize

  return filteredData.value.slice(start, end)
})


function handleAdd() {
  isEdit.value = false
  //dialogTitle.value = '新增角色'
  Object.assign(roleForm, {
    id: 0,
    name: '',
    code: '',
    sort: 0,
    status: 1,
    description: ''
  })
  dialogVisible.value = true
}

function handleEdit(row: any) {
  isEdit.value = true
  Object.assign(roleForm, row)
  dialogVisible.value = true
}

async function handleDelete(row: any) {
  try{
    await ElMessageBox.confirm(
      t('role.messages.deleteConfirm', { name: row.name }),
      t('actions.confirm'),
      {
        type: 'warning',
        confirmButtonText: t('actions.confirm'),
        cancelButtonText: t('actions.cancel')
      }
    )
  } catch {
    // 点取消或关闭，正常退出
    return
  } 
  await deleteRole(row.id)
  sourceData.value = sourceData.value.filter(
    item => item.id !== row.id
  )

  // 修复分页
  if (
    tableData.value.length === 1 &&
    pagination.page > 1
  ) {
    pagination.page--
  }
  ElMessage.success(t('actions.deleted'))
  //loadData()
}

// const selectedRows = ref<any[]>([])
// // function handleSelectionChange(rows: any[]) {
// //   selectedRows.value = rows
// // }

// async function handleBatchDelete() {
//   if (!selectedRows.value.length) {
//     return ElMessage.warning('请选择数据')
//   }
//   await ElMessageBox.confirm(
//     '确认删除选中角色吗？',
//     '提示',
//     {
//       type: 'warning'
//     }
//   )
//   ElMessage.success(t('actions.deleted'))
//   //loadData()
// }

const submitForm = async () => {
  if (!roleForm.name) {
    return ElMessage.warning(t('role.validation.nameRequired'))
  }
  if (!roleForm.code) {
    return ElMessage.warning(t('role.validation.codeRequired'))
  }
  submitLoading.value = true
  try {
    if (isEdit.value) {
      await updateRole(roleForm.id, {
        name: roleForm.name,
        code: roleForm.code,
        sort: roleForm.sort,
        status: roleForm.status,
        description: roleForm.description
      })
      const index = sourceData.value.findIndex(item => item.id === roleForm.id)
      if (index !== -1) sourceData.value[index] = { ...sourceData.value[index], ...roleForm }
      ElMessage.success(t('role.messages.editSuccess'))

    } else {
      await addRole(roleForm)
      await loadRoles()
      ElMessage.success(t('role.messages.addSuccess'))
    }

    dialogVisible.value = false
  } catch (e: any) {
    return ElMessage.error(e.message ?? t('role.messages.saveFailed'))
  } finally {
    submitLoading.value = false  // 无论成功失败都要还原
  }
  //loadData()
}


// const menuTree = ref([
//   {
//     id: 1,
//     title: '首页'
//   },
//   {
//     id: 2,
//     title: '系统管理',
//     children: [
//       {
//         id: 21,
//         title: '用户管理'
//       },
//       {
//         id: 22,
//         title: '角色管理'
//       },
//       {
//         id: 23,
//         title: '菜单管理'
//       }
//     ]
//   },
//   {
//     id: 3,
//     title: '客户管理'
//   },
//   {
//     id: 4,
//     title: '订单管理'
//   }
// ])

// function handlePermission(row: any) {
//   currentRoleId.value = row.id
//   permissionVisible.value = true
//   nextTick(() => {
//     treeRef.value?.setCheckedKeys([
//       1,
//       2,
//       21,
//       22
//     ])
//   })
// }

// function getAllMenuIds(data: any[]) {
//   const ids: number[] = []
//   function loop(arr: any[]) {
//     arr.forEach(item => {
//       ids.push(item.id)
//       if (item.children) {
//         loop(item.children)
//       }
//     })
//   }
//   loop(data)
//   return ids
// }

// function checkAll() {
//   treeRef.value?.setCheckedKeys(
//     getAllMenuIds(menuTree.value)
//   )
// }

// function clearAll() {
//   treeRef.value?.setCheckedKeys([])
// }

// function savePermission() {
//   const ids = treeRef.value?.getCheckedKeys()
//   console.log(ids)
//   ElMessage.success('权限保存成功')
//   permissionVisible.value = false
// }
const currentRole = ref<Role | null>(null)
// const currentRole = ref(null)
const permDialogRef = ref<InstanceType<typeof PermissionDialog> | null>(null)
async function openPermission(role: Role) {
  currentRole.value = role
  const [menuIds] = await Promise.all([
    // getMenuTree(),
    getRoleMenuIds(role.id)
  ])
  permDialogRef.value?.open(role, menuIds.data)  // 调用子组件的 open 方法
}
interface SavePermissionPayload {
  roleId: number
  menuIds: number[]
  permissions: string[]
  done: (success?: boolean) => void  // ← 加这行
}

async function handleSavePermission({ roleId, menuIds, permissions,done }: SavePermissionPayload) {
  // 调用接口保存
  //console.log('保存权限', { roleId, menuIds, permissions })
  try {
    // await saveRoleMenus(roleId, menuIds).then(() => {
    //   ElMessage.success('权限保存成功')
    // })
    await saveRoleMenus(roleId, menuIds)
    ElMessage.success(t('role.permission.saveSuccess'))
    done(true) 
  } catch (e: any) {
    done(false)  
    return ElMessage.error(e.message ?? t('role.permission.saveFailed'))
  }
}
</script>

<style scoped>
.role-page {
  display: flex;
  flex-direction: column;
  gap: 8px;
  height: 100%;
}

.search-card {
  border-radius: 12px;
}

/* .toolbar {
  display: flex;
  justify-content: space-between;
}

.toolbar-left {
  display: flex;
  gap: 10px;
} */

.pagination {
  margin-top: 4px;
  display: flex;
  justify-content: flex-end;
}


.page-header {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 2px 14px 0;
  min-height: 32px;
}

.title {
  font-size: 16px;
  font-weight: 700;
  /* font-weight: 600; */
  color: var(--el-text-color-primary);
}

/* .desc {
  margin-top: 6px;
  font-size: 14px;
  color: #909399;
} */

/* search panel */
.search-panel {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 16px;
  /* background: #fff; */
  border-radius: 8px;
  box-sizing: border-box;
}

.search-left {
  display: flex;
  align-items: center;
  gap: 20px;
}

.panel-title {
  font-size: 15px;
  font-weight: 600;
  /* color: #303133; */
  white-space: nowrap;
}

.query-item {
  display: flex;
  align-items: center;
  gap: 10px;
}

.query-label {
  font-size: 14px;
  color: var(--el-text-color-regular);
  white-space: nowrap;
}

.search-right {
  display: flex;
  align-items: center;
  gap: 10px;
}


.table-wrapper {
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 12px;
  box-sizing: border-box;
  /* background-color: #fff; */
}

.table-content {
  flex: 1;
  min-height: 0;
  overflow: hidden;
  height: 100%;
}

.table-content :deep(.el-table) {
  height: 100%;
}

.pagination {
  height: 56px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 0 14px;
  /* border-top: 1px solid #ebeef5; */
  /* background: #fff; */
}

:deep(.el-table th.el-table__cell) {
  background: var(--el-fill-color-light);
  color: var(--el-text-color-regular);
  font-weight: 600;
}

:deep(.el-table td.el-table__cell) {
  padding: 8px 0;
}

:deep(.el-input__wrapper),
:deep(.el-select__wrapper) {
  border-radius: 6px;
}
</style>
