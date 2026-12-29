pub fn should_resume(state:i32,exiting:bool,changing:bool)->bool{
    matches!(state,2|4..=7)&&!exiting&&!changing
}
pub fn should_start(login:bool,resume:bool,state:i32,exiting:bool)->bool{
    (login||resume)&&state==1&&!exiting
}
#[cfg(test)]
mod tests{
    use super::*;
    #[test]
    fn wake_after_manual_stop(){
        assert!(!should_resume(1,false,false));
        assert!(!should_resume(4,false,true));
        assert!(!should_resume(6,true,false));
        assert!(!should_start(false,false,1,false));
        assert!(should_resume(6,false,false));

    }
    #[test]
    fn start_only_with_saved_idle_profile(){
        for code in [0,2,3,4,5,6,7,13]{
            assert!(!should_start(true,true,code,false));
        }
        assert!(should_start(false,true,1,false));
        assert!(should_start(true,false,1,false));
        assert!(!should_start(true,true,1,true));
    }
}

pub const MAX_RECOVERIES:u8=2;

pub fn can_recover(previous:i32, current:i32, pending:i32, exiting:bool, used:u8)->bool{
    matches!(previous,2..=7) && current==1 && matches!(pending,0|121) && !exiting && used<MAX_RECOVERIES
}

#[cfg(test)]
#[test]
fn crash_recovery_is_bounded_and_yields_to_user_actions(){
    for active in 2..=7 {
        assert!(can_recover(active,1,0,false,0));
        assert!(can_recover(active,1,0,false,1));
        assert!(!can_recover(active,1,0,false,2));
        assert!(can_recover(active,1,121,false,0)); // Settings queued during a poll.
        for pending in [2,109,120] {
            assert!(!can_recover(active,1,pending,false,0));
        }
    }
    assert!(!can_recover(4,1,0,true,0));
    assert!(!can_recover(1,1,0,false,0));
    assert!(!can_recover(4,0,0,false,0));
    assert!(!can_recover(6,7,0,false,0));
}
