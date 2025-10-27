-- SEED DATA UNTUK TABEL users, posts, follows

-- 1️⃣ Insert Users
INSERT INTO "users" ("username", "password_hash")
VALUES
    ('ilham', '$2a$10$R/ZsUHD5z2R6HjSH7KZ3kOmBoDCN9nGv8/2cZqydDYtHkPPKpmGz6'), -- password: 123456
    ('dimas', '$2a$10$R/ZsUHD5z2R6HjSH7KZ3kOmBoDCN9nGv8/2cZqydDYtHkPPKpmGz6'),
    ('sari', '$2a$10$R/ZsUHD5z2R6HjSH7KZ3kOmBoDCN9nGv8/2cZqydDYtHkPPKpmGz6'),
    ('budi', '$2a$10$R/ZsUHD5z2R6HjSH7KZ3kOmBoDCN9nGv8/2cZqydDYtHkPPKpmGz6'),
    ('nina', '$2a$10$R/ZsUHD5z2R6HjSH7KZ3kOmBoDCN9nGv8/2cZqydDYtHkPPKpmGz6');

-- 2️⃣ Insert Posts
INSERT INTO "posts" ("user_id", "content")
VALUES
    (1, 'Hari ini saya mulai belajar Golang dan GORM!'),
    (1, 'Lanjut ngerjain proyek backend NewsFeed 💻'),
    (2, 'Baru saja deploy API pertama saya ke Docker 🚀'),
    (3, 'Ngopi dulu sebelum debugging ☕'),
    (4, 'Belajar Next.js bareng teman-teman komunitas.'),
    (5, 'Hari ini cuaca cerah, semangat ngoding!'),
    (2, 'Pengen bikin fitur komentar nanti sore.'),
    (3, 'Menulis dokumentasi itu penting banget ternyata 😅'),
    (4, 'Baru belajar JWT authentication, seru!'),
    (5, 'Frontend dan backend akhirnya nyambung 🎉');

-- 3️⃣ Insert Follows
-- ilham (1) follow dimas (2), sari (3)
INSERT INTO "follows" ("follower_id", "followee_id")
VALUES
    (1, 2),
    (1, 3),
    (2, 1),
    (2, 3),
    (3, 1),
    (3, 2),
    (4, 1),
    (5, 2);