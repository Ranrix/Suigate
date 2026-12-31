package repository

import "sui-admin/models"

func GetRoleList() (list []models.Role, total int64, err error) {
	err = db.Model(&models.Role{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}
	err = db.Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func GetRoleByID(id int) (role *models.Role, err error) {
	var srole models.Role
	err = db.First(&srole, id).Error
	if err != nil {
		return nil, err
	}
	return &srole, nil
}

func AddRole(role *models.Role) error {
	return db.Create(role).Error
}

func UpdateRole(role *models.Role) error {
	return db.Save(role).Error
}

func DeleteRole(id int) error {
	return db.Delete(&models.Role{}, id).Error
}

func DeleteRoleMenuByRoleId(roleid int) error {
	return db.Where("role_id = ?", roleid).Delete(&models.Role_Menu{}).Error
}

func BatchInsertRoleMenu(roleId int, menuIds []int) error {
	if len(menuIds) == 0 {
		return nil
	}
	for _, menuId := range menuIds {
		item := models.Role_Menu{
			RoleId: roleId,
			MenuId: menuId,
		}
		if err := db.Create(&item).Error; err != nil {
			return err
		}
	}
	return nil
}

func GetMenuIdsByRoleId(roleId int) ([]int, error) {
	var menuIds []int
	err := db.Model(&models.Role_Menu{}).
		Where("role_id = ?", roleId).
		Pluck("menu_id", &menuIds).Error
	return menuIds, err
}
