package command

// SkillCatalog is what /skills needs. *skills.Collection implements it.
type SkillCatalog interface {
	// Skills returns the names of the registered skills.
	Skills() []string
}

type skillsCmd struct{ coll SkillCatalog }

// Skills returns the /skills command, which lists the skills in coll.
func Skills(coll SkillCatalog) Command {
	return skillsCmd{coll: coll}
}

func (skillsCmd) Name() string {
	return "skills"
}

func (skillsCmd) Help() string {
	return "List available skills"
}

func (c skillsCmd) Run(ctx Context, _ string) error {
	printList(ctx, "Skills", "No skills registered.", c.coll.Skills())
	return nil
}
