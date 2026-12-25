DROP INDEX IF EXISTS ux_stockpile_resources_stockpile_item_active;
DROP INDEX IF EXISTS ux_project_tasks_project_task_active;
DROP INDEX IF EXISTS ux_project_tasks_task_active;
DROP INDEX IF EXISTS ux_task_participants_task_user_active;

DELETE FROM task_participants WHERE deleted = 1;
DELETE FROM project_tasks WHERE deleted = 1;
DELETE FROM stockpile_resources WHERE deleted = 1;
DELETE FROM announcements WHERE deleted = 1;
DELETE FROM markdown_files WHERE deleted = 1;
DELETE FROM projects WHERE deleted = 1;
DELETE FROM stockpiles WHERE deleted = 1;

CREATE TABLE project_tasks_restore (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    task_id INTEGER NOT NULL REFERENCES tasks(id),
    UNIQUE(project_id, task_id),
    UNIQUE(task_id)
);
INSERT INTO project_tasks_restore (id, project_id, task_id)
    SELECT id, project_id, task_id FROM project_tasks;
DROP TABLE project_tasks;
ALTER TABLE project_tasks_restore RENAME TO project_tasks;

CREATE TABLE task_participants_restore (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE(task_id, user_id)
);
INSERT INTO task_participants_restore (id, task_id, user_id)
    SELECT id, task_id, user_id FROM task_participants;
DROP TABLE task_participants;
ALTER TABLE task_participants_restore RENAME TO task_participants;

ALTER TABLE projects DROP COLUMN deleted;
ALTER TABLE stockpiles DROP COLUMN deleted;
ALTER TABLE stockpile_resources DROP COLUMN deleted;
ALTER TABLE announcements DROP COLUMN deleted;
ALTER TABLE markdown_files DROP COLUMN deleted;

CREATE UNIQUE INDEX ux_stockpile_resources_stockpile_item
    ON stockpile_resources (stockpile_id, item_id);
