from django.db import models
from django.contrib.auth.models import User


class Profile(models.Model):
    user = models.OneToOneField(User, on_delete=models.CASCADE, related_name="profile")
    bio = models.TextField(null=True, blank=True)
    xp = models.PositiveIntegerField(default=0)
    location = models.CharField(max_length=50, null=True, blank=True)
    created_at = models.DateTimeField(auto_now_add=True)

    def __str__(self):
        return f"Profile<{self.user.username}>"


class Article(models.Model):
    title = models.CharField(max_length=100)
    image = models.ImageField(upload_to="images/articles/")
    content = models.TextField()
    tags = models.JSONField(default=list)
    read_count = models.PositiveIntegerField(default=0)
    created_at = models.DateTimeField(auto_now_add=True)

    def __str__(self):
        return f"Article<{self.title}, {self.read_count}>"


class Language(models.Model):
    title = models.CharField(max_length=50)
    slug = models.SlugField(max_length=50, unique=True)
    image = models.CharField(max_length=255)
    description = models.TextField()

    def __str__(self):
        return f"Language<{self.title}>"


class Course(models.Model):
    FIELDS = [
        ("beginner", "Beginner"),
        ("intermediate", "Intermediate"),
        ("backend", "Backend"),
        ("frontend", "Frontend"),
        ("data_science", "Data Science"),
        ("machine_learning", "Machine Learning"),
        ("game_development", "Game Development"),
        ("mobile_development", "Mobile Development"),
        ("miscellaneous", "Miscellaneous"),
    ]

    title = models.CharField(max_length=100)
    description = models.TextField()
    slug = models.SlugField(max_length=100, unique=True)
    image = models.ImageField(upload_to="images/courses/")
    field = models.CharField(max_length=50, choices=FIELDS)
    created_at = models.DateTimeField(auto_now_add=True)
    language = models.ForeignKey(Language, on_delete=models.SET_NULL, null=True, related_name="courses")

    def __str__(self):
        return f"Course<{self.title}, {self.language.title if self.language else 'No Language'}>"


class Lesson(models.Model):
    title = models.CharField(max_length=150)
    content = models.TextField()
    lesson_number = models.PositiveIntegerField()
    video_url = models.URLField()
    course = models.ForeignKey(Course, related_name="lessons", on_delete=models.SET_NULL, null=True)

    def __str__(self):
        return f"Lesson<{self.title}>"


class CompletedLesson(models.Model):
    user = models.ForeignKey(Profile, on_delete=models.CASCADE, related_name="lessons_completed")
    lesson = models.ForeignKey(Lesson, on_delete=models.CASCADE, related_name="users_completed")
    completed_at = models.DateTimeField(auto_now_add=True)

    def __str__(self):
        return f"CompletedLesson<{self.user.user.username}, {self.lesson.title}>"


class Comment(models.Model):
    course = models.ForeignKey(Course, on_delete=models.CASCADE, related_name="comments")
    user = models.ForeignKey(Profile, on_delete=models.CASCADE, related_name="comments")
    content = models.TextField()
    created_at = models.DateTimeField(auto_now_add=True)

    def __str__(self):
        return f"Comment<{self.user.user.username}, {self.course.title}>"