package service

import (
	"sui-admin/models"
	"sui-admin/repository"
)

func GetRoleList() (list []models.Role, total int64, err error) {
	return repository.GetRoleList()
}

func GetRoleByID(id int) (role *models.Role, err error) {
	return repository.GetRoleByID(id)
}

func AddRole(role *models.Role) error {
	return repository.AddRole(role)
}

func UpdateRole(role *models.Role) error {
	return repository.UpdateRole(role)
}

func DeleteRole(id int) error {
	return repository.DeleteRole(id)
}

func BatchInsertRoleMenu(roleId int, menuIds []int) error {
	// 先删除原有关联
	if err := repository.DeleteRoleMenuByRoleId(roleId); err != nil {
		return err
	}
	// menuIds 为空则只删不插（清空权限）
	if len(menuIds) == 0 {
		return nil
	}
	return repository.BatchInsertRoleMenu(roleId, menuIds)
}

// 读取角色菜单权限
func GetMenuIdsByRoleId(roleId int) ([]int, error) {
	return repository.GetMenuIdsByRoleId(roleId)
}
