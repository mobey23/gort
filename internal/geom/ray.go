package geom

type Ray struct {
	O   Point3
	Dir Vec3
}

func Ry(origin Point3, dir Vec3) Ray {
	return Ray{origin, dir}
}

func (r Ray) At(t float64) Point3 {
	return r.O.Move(r.Dir.Scale(t))
}

func (r Ray) Nudge(delta Vec3) Ray {
	return Ry(r.O, r.Dir.Add(delta))
}
