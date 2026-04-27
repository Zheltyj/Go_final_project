package db

import (
	"fmt"
	"strconv"
)

const TasksMaxLimit = 50

type Task struct {
	ID      int64  `db:"id" json:"id,string"`
	Date    string `db:"date" json:"date"`
	Title   string `db:"title" json:"title"`
	Comment string `db:"comment" json:"comment"`
	Repeat  string `db:"repeat" json:"repeat"`
}

func AddTask(dtbs *Database, task *Task) (int64, error) {
	var id int64

	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`

	res, err := dtbs.db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, fmt.Errorf("db execute error")
	}
	id, err = res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("last id error")
	}
	return id, nil
}

func Tasks(dtbs *Database, limit int) ([]*Task, error) {
	query := `SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date ASC LIMIT ?`

	rows, err := dtbs.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("db query error")
	}

	defer rows.Close()

	tasks := make([]*Task, 0)
	for rows.Next() {
		var task Task
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, fmt.Errorf("rows scan error")
		}
		tasks = append(tasks, &task)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func GetTask(dtbs *Database, id string) (*Task, error) {
	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`
	i, _ := strconv.ParseInt(id, 10, 64)
	var task Task
	err := dtbs.db.QueryRow(query, i).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		return nil, fmt.Errorf("get task error")
	}
	return &task, nil
}

func UpdateTask(dtbs *Database, task *Task) error {
	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`

	result, err := dtbs.db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return fmt.Errorf("db execute error")
	}

	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected error")
	}

	if count == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

func DeleteTask(dtbs *Database, id string) error {
	query := `DELETE FROM scheduler WHERE id = ?`

	result, err := dtbs.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("db execute error")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected error")
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

func UpdateDate(dtbs *Database, nextDate string, id string) error {
	query := `UPDATE scheduler SET date = ? WHERE id = ?`

	result, err := dtbs.db.Exec(query, nextDate, id)
	if err != nil {
		return fmt.Errorf("db execute error")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected error")
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found")
	}

	return nil

}
