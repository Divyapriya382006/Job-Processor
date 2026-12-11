package job

type Status string

const(
	Pending Status="PENDING"
	Proceeding Status="PROCEEDING"
	Completed Status="COMPLETED"
	Failed Status="FAILED"
)