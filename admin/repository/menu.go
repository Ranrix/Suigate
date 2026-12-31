package repository

import "sui-admin/models"

func GetMenuList() (list []models.Menu, total int64, err error) {
	err = db.Model(&models.Menu{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}
	err = db.Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func GetNMenuList() (list []*models.Menu, err error) {
	err = db.Order("sort asc, id asc").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

func GetAllMenus() (list []*models.Menu, err error) {
	err = db.Where("status=?", 1).Order("sort asc,id asc").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

func GetMenuByID(id int64) (*models.Menu, error) {
	var menu models.Menu
	err := db.Where("id = ?", id).First(&menu).Error
	if err != nil {
		return nil, err
	}
	return &menu, nil
}

func GetMenuByTitle(title string, excludeID int64) (*models.Menu, error) {
	var menu models.Menu
	query := db.Where("title = ?", title)
	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}
	err := query.First(&menu).Error
	if err != nil {
		return nil, err
	}
	return &menu, nil
}

func CountChildMenus(parentID int64) (int, error) {
	var count int
	err := db.Model(&models.Menu{}).Where("parent_id = ?", parentID).Count(&count).Error
	return count, err
}

func CreateMenu(menu *models.Menu) error {
	return db.Create(menu).Error
}

func UpdateMenu(id int64, updates map[string]interface{}) error {
	return db.Model(&models.Menu{}).Where("id = ?", id).Updates(updates).Error
}

func DeleteMenu(id int64) error {
	return db.Where("id = ?", id).Delete(&models.Menu{}).Error
}

func UpdateMenuStatus(id int64, status int) error {
	return db.Model(&models.Menu{}).Where("id = ?", id).Update("status", status).Error
}

//	func GetMenusByUserID(userID int) ([]*models.Menu, error) {
//		var menus []*models.Menu
//		query := `
//	        SELECT DISTINCT m.id, m.parent_id, m.title, m.type,
//	               m.path, m.component, m.permission, m.icon, m.sort, m.status
//	        FROM sui_menu m
//	        INNER JOIN sui_role_menu rm ON rm.menu_id = m.id
//	        INNER JOIN sui_user_role ur ON ur.role_id = rm.role_id
//	        WHERE ur.user_id = ?
//	          AND m.status = 1
//	        UNION
//	        -- 目录单独全部查出来（type=1 不做权限控制）
//	        SELECT id, parent_id, title, type, path, component, permission, icon, sort, status
//	        FROM sui_menu
//	        WHERE type = 1
//	          AND status = 1
//	        ORDER BY sort ASC
//	    `
//		// gorm 用 Raw().Scan()
//		err := db.Raw(query, userID).Scan(&menus).Error
//		return menus, err
//	}
func GetMenusByUserID(userID int) ([]*models.Menu, error) {
	var menus []*models.Menu
	query := `
        SELECT DISTINCT m.id, m.parent_id, m.title, m.type,
               m.path, m.component, m.permission, m.icon, m.sort, m.status
        FROM sui_menu m
        INNER JOIN sui_role_menu rm ON rm.menu_id = m.id
        INNER JOIN sui_user_role ur ON ur.role_id = rm.role_id
        WHERE ur.user_id = ?
          AND m.status = 1

        UNION

        -- 目录：只保留有权限子菜单的目录
        SELECT id, parent_id, title, type, path, component, permission, icon, sort, status
        FROM sui_menu dir
        WHERE type = 1
          AND status = 1
          AND EXISTS (
              SELECT 1
              FROM sui_menu m2
              INNER JOIN sui_role_menu rm2 ON rm2.menu_id = m2.id
              INNER JOIN sui_user_role ur2 ON ur2.role_id = rm2.role_id
              WHERE ur2.user_id = ?
                AND m2.status = 1
                AND m2.parent_id = dir.id
          )

        ORDER BY sort ASC
    `
	err := db.Raw(query, userID, userID).Scan(&menus).Error
	return menus, err
}
