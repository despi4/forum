-- Removing a category cascades to its posts: retain seed categories if they are in use.
DELETE FROM categories
WHERE id IN ('8d47d55c-5b64-4c15-8d78-3a877468cb01', '8d47d55c-5b64-4c15-8d78-3a877468cb02', '8d47d55c-5b64-4c15-8d78-3a877468cb03')
AND NOT EXISTS (SELECT 1 FROM posts WHERE posts.category_id = categories.id);
