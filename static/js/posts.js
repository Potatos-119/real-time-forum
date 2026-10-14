import { api } from "./api.js";
import { navigate } from "./router.js";

function showError(view, message) {
    const alert = document.createElement("p");
    alert.className = "alert alert-error";
    alert.textContent = message;
    view.replaceChildren(alert);
}

export function addPostCard(parent, post) {
    const card = document.createElement("article");
    card.className = "card spa-post-card";
    const meta = document.createElement("div");
    meta.className = "spa-post-meta";
    const avatar = document.createElement("span");
    avatar.className = "avatar";
    avatar.textContent = (post.username || "?").slice(0, 1).toUpperCase();
    const username = document.createElement("span");
    username.textContent = post.username;
    const date = document.createElement("time");
    date.textContent = new Date(post.createdAt).toLocaleDateString();
    meta.append(avatar, username, date);

    const title = document.createElement("h2");
    const link = document.createElement("a");
    link.href = `#/post/${post.id}`;
    link.textContent = post.title;
    title.append(link);

    const content = document.createElement("p");
    content.className = "spa-post-content";
    content.textContent = post.content;

    const categoryList = document.createElement("div");
    categoryList.className = "spa-category-list";
    (post.categories || []).forEach((category) => {
        const chip = document.createElement("span");
        chip.className = "chip";
        chip.textContent = category.name;
        categoryList.append(chip);
    });

    const stats = document.createElement("p");
    stats.className = "spa-post-stats";
    stats.textContent = `${post.likes} likes | ${post.dislikes} dislikes | ${post.commentCount} comments`;
    card.append(meta, title, content, categoryList, stats);
    parent.append(card);
}

export async function renderFeed(view) {
    view.innerHTML = `
        <section class="feed-container spa-feed">
            <header class="spa-page-heading">
                <div><p class="chat-eyebrow">THE COMMUNITY</p><h1>Latest posts</h1></div>
                <a class="btn btn-accent" href="#/new">+ New post</a>
            </header>
            <form class="spa-filter-form" data-feed-filter>
                <input name="search" aria-label="Search posts" placeholder="Search posts or people">
                <select name="category" aria-label="Filter by category"><option value="">All categories</option></select>
                <select name="sort" aria-label="Sort posts">
                    <option value="newest">Newest</option><option value="oldest">Oldest</option>
                    <option value="likes">Most liked</option><option value="comments">Most discussed</option>
                </select>
                <button class="btn btn-ghost" type="submit">Filter</button>
            </form>
            <div class="spa-post-list" data-post-list><p class="chat-muted">Loading posts...</p></div>
        </section>`;

    const form = view.querySelector("[data-feed-filter]");
    const categorySelect = form.elements.category;
    const postList = view.querySelector("[data-post-list]");
    let posts = [];
    try {
        [posts] = await Promise.all([api("/api/posts"), api("/api/categories").then((categories) => {
            categories.forEach((category) => {
                const option = document.createElement("option");
                option.value = category.name;
                option.textContent = category.name;
                categorySelect.append(option);
            });
        })]);
        const paint = () => {
            const query = form.elements.search.value.trim().toLocaleLowerCase();
            const selectedCategory = categorySelect.value.toLocaleLowerCase();
            const visible = posts.filter((post) => {
                const matchesQuery = !query || `${post.title} ${post.content} ${post.username}`.toLocaleLowerCase().includes(query);
                const matchesCategory = !selectedCategory || (post.categories || []).some((category) => category.name.toLocaleLowerCase() === selectedCategory);
                return matchesQuery && matchesCategory;
            });
            const sort = form.elements.sort.value;
            if (sort === "oldest") visible.reverse();
            if (sort === "likes") visible.sort((a, b) => b.likes - a.likes);
            if (sort === "comments") visible.sort((a, b) => b.commentCount - a.commentCount);
            postList.replaceChildren();
            if (!visible.length) {
                const empty = document.createElement("p");
                empty.className = "chat-muted";
                empty.textContent = posts.length ? "No posts match those filters." : "No posts yet. Start the first conversation.";
                postList.append(empty);
                return;
            }
            visible.forEach((post) => addPostCard(postList, post));
        };
        form.addEventListener("submit", (event) => { event.preventDefault(); paint(); });
        form.elements.sort.addEventListener("change", paint);
        categorySelect.addEventListener("change", paint);
        paint();
    } catch (error) {
        showError(view, error.message);
    }
}

export async function renderNewPost(view) {
    view.innerHTML = `
        <section class="container createpost-page">
            <div class="auth-card createpost-card">
                <p class="chat-eyebrow">CONTRIBUTE</p><h1>Create a post</h1>
                <p class="auth-subtitle">Share something with the community.</p>
                <form class="auth-form" data-create-post>
                    <label for="new-post-title">Title</label><input id="new-post-title" name="title" maxlength="180" required>
                    <label for="new-post-content">Content</label><textarea id="new-post-content" name="content" rows="7" required></textarea>
                    <fieldset class="category-fieldset"><legend>Categories</legend><div class="spa-category-options" data-category-options>Loading categories...</div></fieldset>
                    <p class="alert alert-error" data-form-error hidden></p>
                    <button class="btn btn-accent" type="submit">Publish post</button>
                </form>
            </div>
        </section>`;
    const form = view.querySelector("[data-create-post]");
    const error = form.querySelector("[data-form-error]");
    const categoryOptions = form.querySelector("[data-category-options]");
    try {
        const categories = await api("/api/categories");
        categoryOptions.replaceChildren();
        categories.forEach((category) => {
            const label = document.createElement("label");
            label.className = "category-option";
            const checkbox = document.createElement("input");
            checkbox.type = "checkbox";
            checkbox.name = "categoryIds";
            checkbox.value = category.id;
            const name = document.createElement("span");
            name.textContent = category.name;
            label.append(checkbox, name);
            categoryOptions.append(label);
        });
    } catch (requestError) {
        categoryOptions.textContent = requestError.message;
    }
    form.addEventListener("submit", async (event) => {
        event.preventDefault();
        error.hidden = true;
        const button = form.querySelector("button[type=submit]");
        button.disabled = true;
        try {
            const categoryIds = [...form.querySelectorAll("[name=categoryIds]:checked")].map((input) => Number(input.value));
            const result = await api("/api/posts", { method: "POST", body: {
                title: form.elements.title.value,
                content: form.elements.content.value,
                categoryIds,
            } });
            navigate(`/post/${result.id}`);
        } catch (requestError) {
            error.textContent = requestError.message;
            error.hidden = false;
        } finally {
            button.disabled = false;
        }
    });
}

export async function renderPost(view, postID) {
    view.innerHTML = `<section class="feed-container post-page"><p class="chat-muted">Loading post...</p></section>`;
    try {
        const { post, comments, userReaction, isOwner } = await api(`/api/posts/${postID}`);
        const page = document.createElement("section");
        page.className = "feed-container post-page";
        const back = document.createElement("a");
        back.className = "auth-link";
        back.href = "#/";
        back.textContent = "Back to posts";
        page.append(back);
        addPostCard(page, post);

        const postActions = document.createElement("div");
        postActions.className = "reaction-row spa-reactions";
        const likePost = document.createElement("button");
        likePost.className = "reaction-btn" + (userReaction === 1 ? " is-active" : "");
        likePost.type = "button";
        likePost.textContent = `Like (${post.likes})`;
        const dislikePost = document.createElement("button");
        dislikePost.className = "reaction-btn" + (userReaction === -1 ? " is-active" : "");
        dislikePost.type = "button";
        dislikePost.textContent = `Dislike (${post.dislikes})`;
        postActions.append(likePost, dislikePost);
        if (isOwner) {
            const editPost = document.createElement("button");
            editPost.className = "btn btn-ghost spa-edit-post";
            editPost.type = "button";
            editPost.textContent = "Edit post";
            postActions.append(editPost);
            editPost.addEventListener("click", () => {
                const editForm = document.createElement("form");
                editForm.className = "auth-form card";
                editForm.innerHTML = `<label for="edit-post-title">Title</label><input id="edit-post-title" name="title" maxlength="180" required><label for="edit-post-content">Content</label><textarea id="edit-post-content" name="content" rows="7" required></textarea><p class="alert alert-error" data-form-error hidden></p><button class="btn btn-accent" type="submit">Save</button><button class="btn btn-ghost" type="button" data-cancel>Cancel</button>`;
                editForm.elements.title.value = post.title;
                editForm.elements.content.value = post.content;
                const card = page.querySelector(".spa-post-card");
                card.replaceWith(editForm);
                editForm.querySelector("[data-cancel]").addEventListener("click", () => editForm.replaceWith(card));
                editForm.addEventListener("submit", async (event) => {
                    event.preventDefault();
                    const error = editForm.querySelector("[data-form-error]");
                    try {
                        await api(`/api/posts/${postID}`, { method: "PUT", body: {
                            title: editForm.elements.title.value,
                            content: editForm.elements.content.value,
                        } });
                        await renderPost(view, postID);
                    } catch (requestError) {
                        error.textContent = requestError.message;
                        error.hidden = false;
                    }
                });
            });
            const deletePost = document.createElement("button");
            deletePost.className = "btn btn-ghost spa-delete-post";
            deletePost.type = "button";
            deletePost.textContent = "Delete post";
            postActions.append(deletePost);
            deletePost.addEventListener("click", async () => {
                if (!window.confirm("Delete this post?")) return;
                try {
                    await api(`/api/posts/${postID}`, { method: "DELETE" });
                    navigate("/");
                } catch (error) {
                    showError(view, error.message);
                }
            });
        }
        const submitPostReaction = async (reaction) => {
            try {
                await api(`/api/posts/${postID}/reactions`, { method: "POST", body: { reaction } });
                await renderPost(view, postID);
            } catch (error) {
                showError(view, error.message);
            }
        };
        likePost.addEventListener("click", () => submitPostReaction(1));
        dislikePost.addEventListener("click", () => submitPostReaction(-1));
        page.append(postActions);

        const section = document.createElement("section");
        section.className = "comment-section";
        const heading = document.createElement("h2");
        heading.textContent = `Comments (${comments.length})`;
        section.append(heading);
        comments.slice().reverse().forEach((comment) => {
            const article = document.createElement("article");
            article.className = "comment-item";
            const meta = document.createElement("div");
            meta.className = "comment-meta";
            const name = document.createElement("strong");
            name.textContent = comment.username;
            const date = document.createElement("time");
            date.textContent = new Date(comment.createdAt).toLocaleString();
            meta.append(name, date);
            const content = document.createElement("p");
            content.textContent = comment.content;
            article.append(meta, content);

            const reactions = document.createElement("div");
            reactions.className = "reaction-row spa-reactions";
            const like = document.createElement("button");
            like.className = "reaction-btn" + (comment.userReaction === 1 ? " is-active" : "");
            like.type = "button";
            like.textContent = `Like (${comment.likes})`;
            const dislike = document.createElement("button");
            dislike.className = "reaction-btn" + (comment.userReaction === -1 ? " is-active" : "");
            dislike.type = "button";
            dislike.textContent = `Dislike (${comment.dislikes})`;
            like.addEventListener("click", async () => {
                try {
                    await api(`/api/comments/${comment.id}/reactions`, { method: "POST", body: { reaction: 1 } });
                    await renderPost(view, postID);
                } catch (error) {
                    showError(view, error.message);
                }
            });
            dislike.addEventListener("click", async () => {
                try {
                    await api(`/api/comments/${comment.id}/reactions`, { method: "POST", body: { reaction: -1 } });
                    await renderPost(view, postID);
                } catch (error) {
                    showError(view, error.message);
                }
            });
            reactions.append(like, dislike);
            article.append(reactions);
            section.append(article);
        });

        const form = document.createElement("form");
        form.className = "auth-form spa-comment-form";
        form.innerHTML = `<label for="comment-content">Add a comment</label><textarea id="comment-content" name="content" rows="3" required></textarea><p class="alert alert-error" data-form-error hidden></p><button class="btn btn-accent" type="submit">Comment</button>`;
        form.addEventListener("submit", async (event) => {
            event.preventDefault();
            const error = form.querySelector("[data-form-error]");
            const button = form.querySelector("button[type=submit]");
            button.disabled = true;
            error.hidden = true;
            try {
                await api(`/api/posts/${postID}/comments`, { method: "POST", body: { content: form.elements.content.value } });
                await renderPost(view, postID);
            } catch (requestError) {
                error.textContent = requestError.message;
                error.hidden = false;
                button.disabled = false;
            }
        });
        section.append(form);
        page.append(section);
        view.replaceChildren(page);
    } catch (error) {
        showError(view, error.message);
    }
}