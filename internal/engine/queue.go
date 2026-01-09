package engine

type Job struct {
	Args []string
}

type Queue struct {
	jobs []Job
}

func (q *Queue) Add(j Job) {
	q.jobs = append(q.jobs, j)
}

func (q *Queue) Next() *Job {
	if len(q.jobs) == 0 {
		return nil
	}
	j := q.jobs[0]
	q.jobs = q.jobs[1:]
	return &j
}
