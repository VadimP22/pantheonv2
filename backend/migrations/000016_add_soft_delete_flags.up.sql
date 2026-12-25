ALTER TABLE projects ADD COLUMN deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1));
ALTER TABLE stockpiles ADD COLUMN deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1));
ALTER TABLE stockpile_resources ADD COLUMN deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1));
ALTER TABLE announcements ADD COLUMN deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1));
ALTER TABLE markdown_files ADD COLUMN deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1));

DROP INDEX IF EXISTS ux_stockpile_resources_stockpile_item;
CREATE UNIQUE INDEX ux_stockpile_resources_stockpile_item_active
    ON stockpile_resources (stockpile_id, item_id) WHERE deleted = 0;

CREATE TABLE project_tasks_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    task_id INTEGER NOT NULL REFERENCES tasks(id),
    deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1))
);
INSERT INTO project_tasks_new (id, project_id, task_id)
    SELECT id, project_id, task_id FROM project_tasks;
DROP TABLE project_tasks;
ALTER TABLE project_tasks_new RENAME TO project_tasks;
CREATE UNIQUE INDEX ux_project_tasks_project_task_active
    ON project_tasks (project_id, task_id) WHERE deleted = 0;
CREATE UNIQUE INDEX ux_project_tasks_task_active
    ON project_tasks (task_id) WHERE deleted = 0;

CREATE TABLE task_participants_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1))
);
INSERT INTO task_participants_new (id, task_id, user_id)
    SELECT id, task_id, user_id FROM task_participants;
DROP TABLE task_participants;
ALTER TABLE task_participants_new RENAME TO task_participants;
CREATE UNIQUE INDEX ux_task_participants_task_user_active
    ON task_participants (task_id, user_id) WHERE deleted = 0;
