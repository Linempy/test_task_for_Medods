--- создание колонок
ALTER TABLE tasks ADD COLUMN repeat_rule JSONB;
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS parent_task_id BIGINT;


--- создание поля для даты выполнения задачи
ALTER TABLE tasks ADD COLUMN scheduled_date DATE;
CREATE INDEX idx_tasks_scheduled_date ON tasks(scheduled_date);

--- создание связи для родительких задач
ALTER TABLE tasks 
ADD CONSTRAINT tasks_parent_task_id_fkey 
FOREIGN KEY (parent_task_id) REFERENCES tasks(id) ON DELETE CASCADE;

CREATE INDEX idx_tasks_parent ON tasks(parent_task_id);

