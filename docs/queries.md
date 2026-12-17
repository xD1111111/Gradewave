# SQL-звіти

Запити зберігаються в [db/queries/reports.sql](../db/queries/reports.sql). Параметр `$1` задає рік початку навчального року (`2026` для 2026/27), а `$2` задає семестр. За Bearer-токеном API визначає, чий звіт повертати: для викладача передає його ID у `teacher_id`, для адміністратора передає `NULL`. Приклади результатів взято з `TestReports` за перший семестр 2026/27.

## A1. Середній результат за проведенням

`GET /api/reports/offering-averages` показує проведення, де виставлено щонайменше `min_grades` оцінок. За замовчуванням достатньо `1`. Для кожного проведення SQL окремо підсумовує бали за роботи з однаковим максимумом. Go додає точні дроби `total_cents / max_cents`, множить суму на 100 і ділить на кількість оцінок. До двох знаків округлюється лише готовий відсоток. Усі оцінки, включно з нулем, мають однакову вагу.

```sql
WITH totals AS (
    SELECT o.id AS offering_id, c.title AS course_title, gr.code AS group_code,
        (a.max_points * 100)::bigint AS max_cents,
        trunc(sum(g.points) * 100)::text AS total_cents, count(*) AS grade_count
    FROM course_offerings AS o
    JOIN courses AS c ON c.id = o.course_id
    JOIN groups AS gr ON gr.id = o.group_id
    JOIN assessments AS a ON a.offering_id = o.id
    JOIN grades AS g ON g.assessment_id = a.id
    JOIN enrollments AS e ON e.id = g.enrollment_id AND e.offering_id = o.id
    WHERE o.academic_year = $1 AND o.term = $2
        AND (sqlc.narg(teacher_id)::bigint IS NULL OR o.teacher_id = sqlc.narg(teacher_id))
    GROUP BY o.id, c.title, gr.code, a.max_points
), qualifying AS (
    SELECT offering_id, sum(grade_count)::bigint AS grade_count
    FROM totals
    GROUP BY offering_id
    HAVING sum(grade_count) >= sqlc.arg(min_grades)::bigint
)
SELECT t.offering_id, t.course_title, t.group_code, t.max_cents, t.total_cents, q.grade_count
FROM totals AS t
JOIN qualifying AS q ON q.offering_id = t.offering_id
ORDER BY t.group_code, t.course_title, t.offering_id;
```

| Дисципліна в тестових даних | Група | Оцінок | Середній результат |
| --- | --- | ---: | ---: |
| Databases | IM-11 | 3 | 73,33% |
| Networks | IM-12 | 1 | 60,00% |

З `min_grades=2` лишається тільки рядок `IM-11`.

## A2. Частка результатів від заданого порога

У `GET /api/reports/pass-rates` можна задати `threshold` від `0` до `100`. За замовчуванням поріг дорівнює `60`. `FILTER` рахує оцінки, які дорівнюють порогу або перевищують його. Запит порівнює добутки, тож йому не потрібно округлювати відсоток кожної оцінки.

```sql
WITH counts AS (
    SELECT gr.id AS group_id, gr.code AS group_code, count(*) AS grade_count,
        count(*) FILTER (WHERE 100 * g.points >= sqlc.arg(threshold)::text::numeric * a.max_points) AS passing_count
    FROM course_offerings AS o
    JOIN groups AS gr ON gr.id = o.group_id
    JOIN assessments AS a ON a.offering_id = o.id
    JOIN grades AS g ON g.assessment_id = a.id
    JOIN enrollments AS e ON e.id = g.enrollment_id AND e.offering_id = o.id
    WHERE o.academic_year = $1 AND o.term = $2
        AND (sqlc.narg(teacher_id)::bigint IS NULL OR o.teacher_id = sqlc.narg(teacher_id))
    GROUP BY gr.id, gr.code
)
SELECT group_id, group_code, grade_count, passing_count,
    round(100.0 * passing_count / grade_count, 2)::text AS passing_percent
FROM counts
ORDER BY group_code, group_id;
```

| Група | Оцінок | Від 60% | Частка |
| --- | ---: | ---: | ---: |
| IM-11 | 3 | 2 | 66,67% |
| IM-12 | 1 | 1 | 100,00% |

## A3. Розподіл оцінок

`GET /api/reports/grade-distribution` завжди повертає всі три діапазони. `LEFT JOIN` залишає в результаті навіть порожні діапазони, а `coalesce` підставляє для них нуль.

```sql
WITH ranges AS (
    SELECT 1 AS bucket, '[0; 60)'::text AS label
    UNION ALL SELECT 2, '[60; 90)'::text
    UNION ALL SELECT 3, '[90; 100]'::text
), counts AS (
    SELECT CASE WHEN 100 * g.points < 60 * a.max_points THEN 1
                WHEN 100 * g.points < 90 * a.max_points THEN 2
                ELSE 3 END AS bucket,
        count(*) AS grade_count
    FROM course_offerings AS o
    JOIN assessments AS a ON a.offering_id = o.id
    JOIN grades AS g ON g.assessment_id = a.id
    JOIN enrollments AS e ON e.id = g.enrollment_id AND e.offering_id = o.id
    WHERE o.academic_year = $1 AND o.term = $2
        AND (sqlc.narg(teacher_id)::bigint IS NULL OR o.teacher_id = sqlc.narg(teacher_id))
    GROUP BY 1
)
SELECT ranges.label::text AS range, coalesce(counts.grade_count, 0)::bigint AS grade_count
FROM ranges
LEFT JOIN counts USING (bucket)
ORDER BY ranges.bucket;
```

| Діапазон | Оцінок |
| --- | ---: |
| `[0; 60)` | 1 |
| `[60; 90)` | 2 |
| `[90; 100]` | 1 |

## A4. Відкриті роботи без оцінки

`GET /api/reports/missing-grades` бере відкриті роботи, доступні кожному зарахованому студенту. Оцінку шукає через `LEFT JOIN` за двома полями: ID зарахування та ID роботи. Якщо в `grades` є рядок із нулем, роботу вже оцінено. Чернетки до звіту не потрапляють.

```sql
SELECT s.id AS student_id, s.full_name, o.id AS offering_id, c.title AS course_title,
    gr.code AS group_code, count(*) AS missing_count
FROM course_offerings AS o
JOIN courses AS c ON c.id = o.course_id
JOIN groups AS gr ON gr.id = o.group_id
JOIN enrollments AS e ON e.offering_id = o.id
JOIN students AS s ON s.id = e.student_id
JOIN assessments AS a ON a.offering_id = o.id AND a.status = 'open'
LEFT JOIN grades AS g ON g.assessment_id = a.id AND g.enrollment_id = e.id
WHERE o.academic_year = $1 AND o.term = $2 AND g.enrollment_id IS NULL
    AND (sqlc.narg(teacher_id)::bigint IS NULL OR o.teacher_id = sqlc.narg(teacher_id))
GROUP BY s.id, o.id, c.title, gr.code
ORDER BY gr.code, c.title, s.full_name, o.id, s.id;
```

| Студент | Дисципліна | Група | Робіт без оцінки |
| --- | --- | --- | ---: |
| Student Two | Databases | IM-11 | 1 |
