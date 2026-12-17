# Схема Gradewave

```mermaid
erDiagram
    GROUPS ||--o{ STUDENTS : contains
    GROUPS ||--o{ COURSE_OFFERINGS : studies
    TEACHERS ||--o{ COURSE_OFFERINGS : teaches
    COURSES ||--o{ COURSE_OFFERINGS : offered_as
    STUDENTS ||--o{ ENROLLMENTS : enrolls
    COURSE_OFFERINGS ||--o{ ENROLLMENTS : admits
    COURSE_OFFERINGS ||--o{ ASSESSMENTS : includes
    ENROLLMENTS ||--o{ GRADES : receives
    ASSESSMENTS ||--o{ GRADES : has
    GRADES ||--o{ GRADE_FEEDBACK : receives
```

PostgreSQL генерує значення для простих первинних ключів `id` через `bigint GENERATED ALWAYS AS IDENTITY`. Для всіх зовнішніх ключів діє `ON DELETE RESTRICT ON UPDATE RESTRICT`. Лише `grade_feedback.created_at` допускає `NULL`.

| Таблиця | Призначення, стовпці та обмеження |
| --- | --- |
| `groups` | Навчальні групи: `id` (PK), `code text` (унікальний код у верхньому регістрі). |
| `students` | Студенти: `id` (PK), `group_id bigint` (FK → `groups`), `student_number text` (унікальний номер у верхньому регістрі), `full_name text`. |
| `teachers` | Викладачі: `id` (PK), `full_name text`, `email text` (унікальна адреса в нижньому регістрі). |
| `courses` | Дисципліни: `id` (PK), `code text` (унікальний код у верхньому регістрі), `title text`. |
| `course_offerings` | Проведення: `id` (PK), `course_id`, `group_id`, `teacher_id` (`bigint`, FK на відповідні довідники), `academic_year smallint` (2000–9998), `term smallint` (1 або 2). Унікальна комбінація дисципліни, групи, року та семестру. |
| `enrollments` | Зарахування: `id` (PK), `offering_id bigint` (FK → `course_offerings`), `student_id bigint` (FK → `students`), `enrolled_at timestamptz` (типово поточний час). Унікальна пара `(offering_id, student_id)`. |
| `assessments` | Оцінювані роботи: `id` (PK), `offering_id bigint` (FK → `course_offerings`), `title text`, `max_points numeric(6,2)` (0.01–9999.99), `status text` (`draft` типово або `open`). Назва унікальна в межах проведення. |
| `grades` | Поточні оцінки: `(enrollment_id bigint, assessment_id bigint)` (складений PK, FK → `enrollments` та `assessments`), `points numeric(6,2)` (0–9999.99), `updated_at timestamptz` (типово поточний час), `version integer` (типово 1, додатна). |
| `grade_feedback` | Коментарі: `id` (PK), `(enrollment_id bigint, assessment_id bigint)` (складений FK → `grades`), `body text` (непорожній), `created_at timestamptz` (типово поточний час, `NULL` для перенесених коментарів). |

## Нормалізація та індекси

У таблиці `grades` бал, час оновлення й версія залежать від обох частин ключа. Назва роботи залежить лише від `assessment_id`, тому її зберігаємо в таблиці робіт. ПІБ зберігаємо в таблиці студентів і знаходимо через `enrollment_id`. Кожен коментар має власний ключ, тож до оцінки можна додати кілька коментарів.

Окрім індексів для PK і `UNIQUE`, схема містить:

- `course_offerings_teacher_period_idx` для проведень викладача за роком і семестром.
- `enrollments_student_offering_idx` для проведень, на які зараховано студента.
- `grades_assessment_enrollment_idx` для вибірки оцінок за роботою.
- `grade_feedback_grade_idx` для завантаження коментарів за ключем оцінки.

Застосунок перевіряє правила, що залежать від кількох таблиць, у транзакціях. Під час зарахування або зміни групи він блокує запис студента. При відкритті, видаленні чи оцінюванні роботи блокує запис роботи. Бал оновлюється, якщо версія збігається з очікуваною.

## Міграції

У [початковій схемі](../db/migrations/00001_initial.sql) кожна оцінка має місце для одного коментаря в `grades.feedback`. Перед запуском нової версії зупиніть старий API та інші процеси, що пишуть у базу.

1. [00002](../db/migrations/00002_grade_feedback.sql) створює таблицю коментарів і переносить непорожній текст із `created_at = NULL`.
2. [00003](../db/migrations/00003_rename_max_points.sql) перейменовує `max_score` на `max_points` зі збереженням значень і обмежень.
3. [00004](../db/migrations/00004_remove_legacy_feedback.sql) блокує записи й звіряє коментарі. Якщо є розбіжність, міграція відкочує транзакцію. Якщо всі коментарі на місці, вона видаляє старий стовпець.

Goose не відкочує версії міграцій коментарів: в одному стовпці не помістяться кілька коментарів до оцінки. `TestMigrateExistingGrades` перевіряє успішне перенесення й відкат транзакції при розбіжності.
