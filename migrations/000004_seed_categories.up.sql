INSERT INTO categories (id, name) VALUES
 ('8d47d55c-5b64-4c15-8d78-3a877468cb01', 'General'),
 ('8d47d55c-5b64-4c15-8d78-3a877468cb02', 'Technology'),
 ('8d47d55c-5b64-4c15-8d78-3a877468cb03', 'Questions')
ON CONFLICT DO NOTHING;
