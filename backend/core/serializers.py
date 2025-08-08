from rest_framework import serializers
from .models import Profile, Article, Language, Course, Lesson, CompletedLesson, Comment
from django.contrib.auth.models import User


class UserSerializer(serializers.ModelSerializer):
    class Meta:
        model = User
        fields = ['id', 'username', 'email']


class ProfileSerializer(serializers.ModelSerializer):
    user = UserSerializer(read_only=True)

    class Meta:
        model = Profile
        fields = ['id', 'user', 'bio', 'xp', 'location', 'created_at']


class ArticleSerializer(serializers.ModelSerializer):
    class Meta:
        model = Article
        fields = ['id', 'title', 'image', 'content', 'tags', 'read_count', 'created_at']


class LanguageSerializer(serializers.ModelSerializer):
    class Meta:
        model = Language
        fields = ['id', 'title', 'slug', 'image', 'description']


class LessonSerializer(serializers.ModelSerializer):
    class Meta:
        model = Lesson
        fields = ['id', 'title', 'content', 'lesson_number', 'video_url', 'course']


class CourseSerializer(serializers.ModelSerializer):
    language = LanguageSerializer(read_only=True)
    lessons = LessonSerializer(many=True, read_only=True)

    class Meta:
        model = Course
        fields = ['id', 'title', 'description', 'slug', 'image', 'field', 'created_at', 'language', 'lessons']


class CompletedLessonSerializer(serializers.ModelSerializer):
    lesson = LessonSerializer(read_only=True)
    user = ProfileSerializer(read_only=True)

    class Meta:
        model = CompletedLesson
        fields = ['id', 'user', 'lesson', 'completed_at']


class CommentSerializer(serializers.ModelSerializer):
    user = ProfileSerializer(read_only=True)
    course = CourseSerializer(read_only=True)

    class Meta:
        model = Comment
        fields = ['id', 'course', 'user', 'content', 'created_at']