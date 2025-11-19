CREATE TABLE IF NOT EXISTS user_roles (
    ID SERIAL PRIMARY KEY,
    user_id UUID NOT NULL,
    role_id INT NOT NULL,
    FOREIGN KEY(user_id) REFERENCES users(id),
    FOREIGN KEY(role_id) REFERENCES roles(id)
)