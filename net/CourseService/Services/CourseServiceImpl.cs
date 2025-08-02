using Grpc.Core;

namespace CourseService.Services;

public class CourseServiceImpl : CourseService.CourseServiceBase
{
    public override Task<CourseList> GetCourses(Empty request, ServerCallContext context)
    {
        var courses = new CourseList();
        courses.Courses.AddRange(new[]
        {
            new Course { Id = "c1", Title = "GoLang 101", Description = "Temel GoLang eğitimi" },
            new Course { Id = "c2", Title = "Microservices Basics", Description = "Dağıtık sistemlere giriş" },
            new Course { Id = "c3", Title = "Docker Essentials", Description = "Konteyner temelleri" }
        });

        return Task.FromResult(courses);
    }   
}
